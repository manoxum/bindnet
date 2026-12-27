package tunnel

import (
	"bindnet/vpn-egress/internal/profiles"
	"bindnet/vpn-egress/internal/selection"
	"bindnet/vpn-egress/internal/tunnel/egress"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type guarded struct{ manager *Manager }

// A response belongs to the verified tunnel generation that opened it. Rotation
// cancels DNS, dials and streams before OpenVPN is stopped or a new tunnel starts.
func (g guarded) RoundTrip(req *http.Request) (*http.Response, error) {
	m := g.manager
	m.mu.Lock()
	if !m.ready || time.Since(m.verifiedAt) >= time.Minute || m.lease == nil {
		m.mu.Unlock()
		return nil, fmt.Errorf("VPN is not verified")
	}
	ctx, cancel := context.WithCancel(req.Context())
	stop := context.AfterFunc(m.lease, cancel)
	generation := m.generation
	m.mu.Unlock()
	res, err := m.client.Transport.RoundTrip(req.Clone(ctx))
	if err != nil {
		stop()
		cancel()
		return nil, generationError{err, generation}
	}
	if res.Header == nil {
		res.Header = http.Header{}
	}
	res.Header.Set("X-VPN-Generation", strconv.FormatUint(generation, 10))
	res.Body = &leasedBody{ReadCloser: res.Body, release: func() { stop(); cancel() }}
	return res, nil
}

type leasedBody struct {
	io.ReadCloser
	release func()
}

func (b *leasedBody) Close() error { defer b.release(); return b.ReadCloser.Close() }

func (m *Manager) invalidate() {
	if m.selection != nil {
		m.selection.Invalidate()
	}
	m.mu.Lock()
	m.ready = false
	if m.revoke != nil {
		m.revoke()
	}
	m.mu.Unlock()
	m.client.CloseIdleConnections()
}

func (m *Manager) ProfileStore() *profiles.Store { return m.profiles }

func (m *Manager) ClientFor(policy selection.Policy) *http.Client {
	return &http.Client{Transport: selected{m, policy}, CheckRedirect: m.client.CheckRedirect}
}

type selected struct {
	manager *Manager
	policy  selection.Policy
}

func (s selected) RoundTrip(req *http.Request) (*http.Response, error) {
	if s.manager.selection == nil {
		return guarded{s.manager}.RoundTrip(req)
	}
	release, err := s.manager.selection.Acquire(req.Context(), s.policy)
	if err != nil {
		return nil, err
	}
	res, err := (guarded{s.manager}).RoundTrip(req)
	if err != nil {
		release()
		return nil, err
	}
	res.Body = &leasedBody{ReadCloser: res.Body, release: release}
	return res, nil
}

type generationError struct {
	error
	generation uint64
}

func (e generationError) Unwrap() error         { return e.error }
func (e generationError) VPNGeneration() uint64 { return e.generation }

type selectedConn struct {
	net.Conn
	release func()
	once    sync.Once
}

func (c *selectedConn) Close() error {
	defer c.once.Do(c.release)
	return c.Conn.Close()
}

func (m *Manager) DialFor(ctx context.Context, policy selection.Policy, target string) (net.Conn, error) {
	if m.selection == nil {
		return nil, fmt.Errorf("VPN selection unavailable")
	}
	release, err := m.selection.Acquire(ctx, policy)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	if !m.ready || m.lease == nil || time.Since(m.verifiedAt) >= time.Minute {
		m.mu.Unlock()
		release()
		return nil, fmt.Errorf("VPN is not verified")
	}
	connection, cancel := context.WithCancel(ctx)
	stopGeneration := context.AfterFunc(m.lease, cancel)
	generation := m.generation
	m.mu.Unlock()
	conn, err := egress.DialerFor(m.routing)(connection, "tcp4", target)
	if err != nil {
		stopGeneration()
		cancel()
		release()
		return nil, generationError{err, generation}
	}
	stopConnection := context.AfterFunc(connection, func() { _ = conn.Close() })
	return &selectedConn{Conn: conn, release: func() { stopConnection(); stopGeneration(); cancel(); release() }}, nil
}

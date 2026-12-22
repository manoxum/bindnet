package tunnel

import (
	"bindnet/vpn-egress/internal/selection"
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"fmt"
	"net"
	"net/netip"
	"time"
)

func (m *Manager) connect(ctx context.Context, index int, server vpngate.Server, baseline netip.Addr) error {
	m.mu.Lock()
	m.blocked = false
	m.mu.Unlock()
	p, err := start(ctx, server, m.routing)
	if err != nil {
		return err
	}
	defer m.routing.Remove()
	defer p.stop()
	defer m.invalidate()
	defer m.client.CloseIdleConnections()
	probeCtx, cancel := context.WithTimeout(ctx, 35*time.Second)
	err = p.wait(probeCtx)
	if err == nil {
		err = m.routing.Install(probeCtx)
	}
	if err == nil {
		err = m.verify(probeCtx, index, baseline)
	}
	cancel()
	if err != nil {
		return err
	}
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case reason := <-m.rotate:
			return &rotation{reason}
		case err := <-p.done:
			p.done <- err
			return &rotation{"OpenVPN connection closed"}
		case <-ticker.C:
			if err := m.verify(ctx, index, baseline); err != nil {
				return err
			}
		}
	}
}

type rotation struct{ reason string }

func (e *rotation) Error() string { return e.reason }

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
	conn, err := vpnDialerFor(m.routing)(connection, "tcp4", target)
	if err != nil {
		stopGeneration()
		cancel()
		release()
		return nil, generationError{err, generation}
	}
	stopConnection := context.AfterFunc(connection, func() { _ = conn.Close() })
	return &selectedConn{Conn: conn, release: func() { stopConnection(); stopGeneration(); cancel(); release() }}, nil
}

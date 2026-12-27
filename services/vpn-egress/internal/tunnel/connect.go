package tunnel

import (
	"bindnet/vpn-egress/internal/tunnel/openvpn"
	"bindnet/vpn-egress/internal/tunnel/probe"
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"net/netip"
	"sync/atomic"
	"time"
)

func (m *Manager) connect(ctx context.Context, index int, server vpngate.Server, baseline netip.Addr) error {
	m.mu.Lock()
	m.blocked = false
	m.mu.Unlock()
	p, err := openvpn.Start(ctx, server, m.routing)
	if err != nil {
		return err
	}
	defer m.routing.Remove()
	defer p.Stop()
	defer m.invalidate()
	defer m.client.CloseIdleConnections()
	probeCtx, cancel := context.WithTimeout(ctx, 35*time.Second)
	err = p.Wait(probeCtx)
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
		case err := <-p.Done:
			p.Done <- err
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

func (m *Manager) verify(ctx context.Context, index int, baseline netip.Addr) error {
	ip, err := probe.ExternalIP(ctx, m.client)
	if err != nil {
		return fmt.Errorf("VPN health probe failed: %w", err)
	}
	if baseline.IsValid() && ip == baseline {
		return fmt.Errorf("VPN exit equals unprotected origin")
	}
	m.mu.Lock()
	if m.blocked {
		m.mu.Unlock()
		return fmt.Errorf("VPN exit is blocked")
	}
	if !m.ready {
		m.generation = nextGeneration.Add(1)
		m.connectedAt = time.Now()
		m.lease, m.revoke = context.WithCancel(context.Background())
	}
	m.ready, m.current, m.exitIP, m.lastError = true, index, ip.String(), ""
	m.verifiedAt = time.Now()
	m.pool.Result(index, true, "", time.Now())
	if m.selection != nil {
		m.selection.Verified(m.pool.Records[index].Server)
	}
	_ = m.pool.Save(m.path)
	m.mu.Unlock()
	return nil
}

var nextGeneration atomic.Uint64

func init() {
	var seed [4]byte
	if _, err := rand.Read(seed[:]); err != nil {
		panic("cannot create VPN generation identity")
	}
	// Random restart identity plus a monotonic process counter, kept below the
	// JavaScript integer precision limit for the dashboard's generation tokens.
	nextGeneration.Store((uint64(binary.BigEndian.Uint32(seed[:])) + 1) << 20)
}

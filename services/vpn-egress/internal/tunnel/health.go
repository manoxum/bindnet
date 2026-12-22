package tunnel

import (
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"strings"
	"sync/atomic"
	"time"
)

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

func (m *Manager) verify(ctx context.Context, index int, baseline netip.Addr) error {
	ip, err := externalIP(ctx, m.client)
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

// An unavailable probe service is not proof that OpenVPN has disconnected.
// Both HTTPS probes use the supplied TUN-bound client and a bounded deadline.
func externalIP(ctx context.Context, client *http.Client) (netip.Addr, error) {
	var last error
	for _, target := range []string{"https://www.cloudflare.com/cdn-cgi/trace", "https://api.ipify.org"} {
		if ctx.Err() != nil {
			return netip.Addr{}, ctx.Err()
		}
		ip, err := probeIP(ctx, client, target)
		if err == nil {
			return ip, nil
		}
		last = err
	}
	return netip.Addr{}, last
}

func probeIP(ctx context.Context, client *http.Client, target string) (netip.Addr, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", target, nil)
	res, err := client.Do(req)
	if err != nil {
		return netip.Addr{}, err
	}
	defer res.Body.Close()
	if target != "https://api.ipify.org" {
		return traceIP(res)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 65))
	ip, parseErr := netip.ParseAddr(strings.TrimSpace(string(data)))
	if err != nil || parseErr != nil || len(data) > 64 || res.StatusCode != 200 || !ip.Is4() || !vpngate.Public(ip) {
		return netip.Addr{}, fmt.Errorf("VPN alternate probe response invalid")
	}
	return ip, nil
}

func traceIP(res *http.Response) (netip.Addr, error) {
	if res.StatusCode != 200 {
		return netip.Addr{}, fmt.Errorf("VPN probe HTTP %d", res.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 8193))
	if err != nil || len(data) > 8192 {
		return netip.Addr{}, fmt.Errorf("VPN probe response invalid")
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "ip=") {
			ip, err := netip.ParseAddr(strings.TrimPrefix(line, "ip="))
			if err == nil && vpngate.Public(ip) {
				return ip, nil
			}
		}
	}
	return netip.Addr{}, fmt.Errorf("VPN probe has no public IPv4")
}

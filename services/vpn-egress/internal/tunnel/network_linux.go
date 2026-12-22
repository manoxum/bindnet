// Package tunnel owns OpenVPN inside this container's network namespace only.
package tunnel

import (
	"bindnet/vpn-egress/internal/tunnel/routing"
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"sync"
	"time"
)

// DNS and every origin connection are bound and marked before any packet leaves.
func HTTPClient() *http.Client {
	return httpClientFor(routing.Config{Device: "tun0", Mark: routing.BaseMark})
}

func httpClientFor(config routing.Config) *http.Client {
	dial := vpnDialerFor(config)
	transport := &http.Transport{Proxy: nil, DialContext: dial, TLSHandshakeTimeout: 15 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second, MaxIdleConns: 8, IdleConnTimeout: 20 * time.Second, DisableCompression: true}
	return &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

func vpnDialerFor(config routing.Config) func(context.Context, string, string) (net.Conn, error) {
	raw := &net.Dialer{Timeout: 15 * time.Second, Control: config.Control}
	resolver := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		return raw.DialContext(ctx, dnsNetwork(network), "1.1.1.1:53")
	}}
	return func(ctx context.Context, _, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil {
			return nil, err
		}
		ips, err := resolver.LookupNetIP(ctx, "ip4", host)
		if err != nil || len(ips) == 0 {
			return nil, fmt.Errorf("VPN DNS unavailable")
		}
		return dialPublic(ctx, ips, port, raw.DialContext)
	}
}

func dnsNetwork(network string) string {
	if network == "tcp" || network == "tcp4" {
		return "tcp4"
	}
	return "udp4"
}

// Validate the whole answer before dialing; alternate public addresses remain
// bound to the same TUN and socket mark, with no direct-network fallback.
func dialPublic(ctx context.Context, ips []netip.Addr, port string, dial func(context.Context, string, string) (net.Conn, error)) (net.Conn, error) {
	for _, ip := range ips {
		if !vpngate.Public(ip) {
			return nil, fmt.Errorf("private origin address refused")
		}
	}
	var last error = fmt.Errorf("VPN DNS unavailable")
	for _, ip := range ips {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		conn, err := dial(ctx, "tcp4", net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
		last = err
	}
	return nil, last
}

type selectedConn struct {
	net.Conn
	release func()
	once    sync.Once
}

func (c *selectedConn) Close() error {
	defer c.once.Do(c.release)
	return c.Conn.Close()
}

func InstallFirewall() error { return routing.InstallFirewall() }

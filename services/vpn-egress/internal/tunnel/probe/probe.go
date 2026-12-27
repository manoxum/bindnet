// Package probe descobre por HTTPS o IP publico com que um cliente HTTP sai.
package probe

import (
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"strings"
	"time"
)

// An unavailable probe service is not proof that OpenVPN has disconnected.
// Both HTTPS probes use the supplied TUN-bound client and a bounded deadline.
func ExternalIP(ctx context.Context, client *http.Client) (netip.Addr, error) {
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

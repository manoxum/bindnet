// Package providers combines public relay catalogs; none grants target access.
package providers

import (
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

const bookPage = "https://www.vpnbook.com/freevpn/openvpn"

var codePattern = regexp.MustCompile(`<code[^>]*>\s*([^<]+)\s*</code>`)
var hostPattern = regexp.MustCompile(`\b(?:fr|de|uk|ca|us)[0-9]{1,4}\.vpnbook\.com\b`)
var remotePattern = regexp.MustCompile(`(?m)^remote\s+(\S+)\s+([0-9]+)\s*$`)

func read(ctx context.Context, c *http.Client, raw string, limit int64) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", raw, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Bindnet public VPN profile discovery")
	res, err := c.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return "", fmt.Errorf("public provider HTTP %d", res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil || int64(len(b)) > limit {
		return "", fmt.Errorf("public provider response exceeds limit")
	}
	return string(b), nil
}

func bookCredentials(page string) (string, string, error) {
	pairs := codePattern.FindAllStringSubmatch(page, 10)
	for i := 0; i+1 < len(pairs); i++ {
		if html.UnescapeString(pairs[i][1]) == "vpnbook" {
			pass := html.UnescapeString(pairs[i+1][1])
			if len(pass) > 0 && len(pass) <= 256 && !strings.ContainsAny(pass, "\r\n\x00") {
				return "vpnbook", pass, nil
			}
		}
	}
	return "", "", fmt.Errorf("public VPNBook credential layout changed")
}

func bookProfile(ctx context.Context, c *http.Client, host, protocol, user, password string) (vpngate.Server, error) {
	raw, err := read(ctx, c, "https://www.vpnbook.com/api/openvpn?"+url.Values{"hostname": {host}, "protocol": {protocol}}.Encode(), 128<<10)
	if err != nil {
		return vpngate.Server{}, err
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip4", host)
	if err != nil || len(ips) == 0 || !vpngate.Public(ips[0]) {
		return vpngate.Server{}, fmt.Errorf("invalid public provider address")
	}
	match := remotePattern.FindStringSubmatch(raw)
	if len(match) != 3 || match[1] != host && match[1] != ips[0].String() {
		return vpngate.Server{}, fmt.Errorf("provider profile remote differs")
	}
	raw = remotePattern.ReplaceAllString(raw, "remote "+ips[0].String()+" "+match[2])
	server, err := vpngate.Profile(raw, vpngate.Server{IP: ips[0].String(), Provider: "vpnbook", Username: user, Password: password, Country: strings.ToUpper(host[:2])})
	if err != nil {
		return vpngate.Server{}, err
	}
	server.ID = "vpnbook-" + host + "-" + protocol
	return server, nil
}

func vpnbook(ctx context.Context) ([]vpngate.Server, error) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	client := &http.Client{Transport: transport, Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer client.CloseIdleConnections()
	page, err := read(ctx, client, bookPage, 2<<20)
	if err != nil {
		return nil, err
	}
	user, password, err := bookCredentials(page)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	hosts := []string{}
	for _, host := range hostPattern.FindAllString(page, -1) {
		if !seen[host] && len(hosts) < 20 {
			seen[host] = true
			hosts = append(hosts, host)
		}
	}
	type target struct{ host, protocol string }
	jobs := make(chan target)
	results := make(chan vpngate.Server, 40)
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				if server, err := bookProfile(ctx, client, job.host, job.protocol, user, password); err == nil {
					results <- server
				}
			}
		}()
	}
	go func() {
		defer close(jobs)
		for _, host := range hosts {
			for _, protocol := range []string{"tcp443", "udp25000"} {
				select {
				case jobs <- target{host, protocol}:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	go func() { wg.Wait(); close(results) }()
	servers := []vpngate.Server{}
	for server := range results {
		servers = append(servers, server)
	}
	if len(servers) == 0 {
		return nil, fmt.Errorf("no validated VPNBook profiles")
	}
	return servers, nil
}

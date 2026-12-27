package pool

import (
	"bindnet/vpn-egress/internal/vpngate/relay"
	"strings"
	"time"
)

func identity(server relay.Server) string {
	if strings.HasPrefix(server.ID, "upload-") {
		return server.ID
	}
	protocol := server.Protocol
	if protocol == "tcp" {
		protocol = "tcp-client"
	}
	return server.Provider + "|" + server.IP + ":" + server.Port + "/" + protocol
}

func CountryCode(code string) string {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "UK" {
		return "GB"
	}
	return code
}

func (p *Pool) MergeSources(feed, local []relay.Server, updated time.Time) {
	servers, seen := []relay.Server{}, map[string]bool{}
	for _, server := range append(append([]relay.Server{}, local...), feed...) {
		server.Country = CountryCode(server.Country)
		key := identity(server)
		if !seen[key] {
			seen[key] = true
			servers = append(servers, server)
		}
	}
	p.Merge(servers, updated)
}

// Add explicit profiles without changing the age of the last public feed.
func (p *Pool) WithLocal(local []relay.Server) {
	feed := []relay.Server{}
	for _, record := range p.Records {
		if !record.Server.Local {
			feed = append(feed, record.Server)
		}
	}
	p.MergeSources(feed, local, p.UpdatedAt)
}

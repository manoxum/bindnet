package profiles

import (
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"fmt"
	"net"
	"net/netip"
	"strings"
)

type Resolver interface {
	LookupNetIP(context.Context, string, string) ([]netip.Addr, error)
}

func (s *Store) Import(ctx context.Context, input Upload, resolver Resolver) (Metadata, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Country = vpngate.CountryCode(input.Country)
	if input.Name == "" || len(input.Name) > 100 || strings.ContainsAny(input.Name, "\x00\r\n") || len(input.Profile) > 128<<10 {
		return Metadata{}, fmt.Errorf("invalid VPN name or profile exceeds128KiB")
	}
	if input.Country != "" && (len(input.Country) != 2 || input.Country[0] < 'A' || input.Country[0] > 'Z' || input.Country[1] < 'A' || input.Country[1] > 'Z') {
		return Metadata{}, fmt.Errorf("invalid country code")
	}
	if (input.Username == "") != (input.Password == "") || len(input.Username) > 256 || len(input.Password) > 256 || strings.ContainsAny(input.Username+input.Password, "\r\n\x00") {
		return Metadata{}, fmt.Errorf("invalid VPN credentials")
	}
	if resolver == nil {
		resolver = net.DefaultResolver
	}
	raw, err := pinRemote(ctx, input.Profile, resolver)
	if err != nil {
		return Metadata{}, err
	}
	server, err := vpngate.LocalProfile(raw)
	if err != nil {
		return Metadata{}, err
	}
	id, err := randomID()
	if err != nil {
		return Metadata{}, err
	}
	server.ID, server.Country, server.Provider = id, input.Country, "uploaded"
	server.Username, server.Password = input.Username, input.Password
	metadata := Metadata{ID: id, Name: input.Name, Country: input.Country, Provider: "uploaded", HasCredentials: input.Username != "", ExpiresAt: input.ExpiresAt}
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := s.load()
	if err != nil {
		return Metadata{}, err
	}
	if len(rows) >= 64 {
		return Metadata{}, fmt.Errorf("at most64 uploaded VPN profiles")
	}
	err = s.write(saved{Metadata: metadata, Server: server})
	return metadata, err
}

// Reconstruct a single remote using a public pinned IPv4. DNS is never passed to OpenVPN.
func pinRemote(ctx context.Context, raw string, resolver Resolver) (string, error) {
	lines := strings.Split(raw, "\n")
	seen := false
	block := ""
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "<") {
			if strings.HasPrefix(line, "</") {
				block = ""
			} else {
				block = line
			}
			continue
		}
		if block != "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != "remote" {
			continue
		}
		if seen || len(fields) != 3 {
			return "", fmt.Errorf("exactly one remote with explicit port is required")
		}
		seen = true
		ips, err := resolver.LookupNetIP(ctx, "ip4", fields[1])
		if err != nil || len(ips) == 0 {
			return "", fmt.Errorf("VPN remote DNS unavailable")
		}
		for _, ip := range ips {
			if !vpngate.Public(ip) {
				return "", fmt.Errorf("VPN remote must resolve only to public IPv4")
			}
		}
		lines[i] = "remote " + ips[0].String() + " " + fields[2]
	}
	if !seen {
		return "", fmt.Errorf("VPN profile has no remote")
	}
	return strings.Join(lines, "\n"), nil
}

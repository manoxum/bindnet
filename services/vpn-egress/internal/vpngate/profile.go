// Package vpngate accepts the official HTTPS public relay feed as data only.
package vpngate

import (
	"fmt"
	"net/netip"
	"strconv"
	"strings"
	"time"
)

type Server struct {
	ID, IP, Country, Protocol, Port, Profile string
	Score, Speed                             int64
	Local                                    bool
	Username, Password, Provider             string
	CertificateOnly                          bool
	ExpiresAt                                time.Time
}

func Public(ip netip.Addr) bool {
	return ip.IsValid() && ip.Is4() && ip.IsGlobalUnicast() && !ip.IsPrivate() && !ip.IsLoopback() &&
		!ip.IsLinkLocalUnicast() && !netip.MustParsePrefix("100.64.0.0/10").Contains(ip) &&
		!netip.MustParsePrefix("192.0.0.0/24").Contains(ip) && !netip.MustParsePrefix("198.18.0.0/15").Contains(ip)
}

// Profile reconstructs an OpenVPN configuration; remote options never execute.
func Profile(raw string, server Server) (Server, error) {
	address, parseErr := netip.ParseAddr(server.IP)
	if len(raw) > 128<<10 || parseErr != nil || !Public(address) {
		return Server{}, fmt.Errorf("invalid profile or relay address")
	}
	blocks, lines := map[string]string{}, strings.Split(raw, "\n")
	remote, protocol := "", ""
	options := map[string]string{"cipher": "AES-128-CBC", "auth": "SHA1", "data-ciphers": "AES-256-GCM:AES-128-GCM:AES-128-CBC", "data-ciphers-fallback": "AES-128-CBC"}
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "<") {
			name := strings.Trim(line, "<>")
			if name != "ca" && name != "cert" && name != "key" && name != "tls-auth" && name != "tls-crypt" || blocks[name] != "" {
				return Server{}, fmt.Errorf("unapproved inline block")
			}
			var content []string
			for i++; i < len(lines) && strings.TrimSpace(lines[i]) != "</"+name+">"; i++ {
				content = append(content, lines[i])
			}
			if i == len(lines) {
				return Server{}, fmt.Errorf("unterminated inline block")
			}
			blocks[name] = strings.Join(content, "\n")
			continue
		}
		fields := strings.Fields(line)
		switch fields[0] {
		case "remote":
			if len(fields) != 3 || remote != "" {
				return Server{}, fmt.Errorf("invalid remote")
			}
			ip, err := netip.ParseAddr(fields[1])
			port, e := strconv.Atoi(fields[2])
			if err != nil || ip.String() != server.IP || e != nil || port < 1 || port > 65535 {
				return Server{}, fmt.Errorf("remote differs from public feed")
			}
			remote, server.Port = fields[1]+" "+fields[2], fields[2]
		case "proto":
			if len(fields) != 2 || protocol != "" {
				return Server{}, fmt.Errorf("invalid protocol")
			}
			protocol = fields[1]
		case "cipher", "auth", "data-ciphers", "data-ciphers-fallback", "tls-cipher", "tls-version-min":
			if len(fields) != 2 || !validOption(fields[0], fields[1]) {
				return Server{}, fmt.Errorf("invalid encryption option")
			}
			options[fields[0]] = fields[1]
		case "key-direction":
			if len(fields) != 2 || fields[1] != "0" && fields[1] != "1" {
				return Server{}, fmt.Errorf("invalid key direction")
			}
			options[fields[0]] = fields[1]
		case "client", "dev", "resolv-retry", "nobind", "persist-key", "persist-tun", "verb", "mute", "remote-cert-tls", "auth-user-pass", "fast-io", "pull", "route-delay", "redirect-gateway":
			// Known source directives are replaced by our fixed local configuration.
		default:
			return Server{}, fmt.Errorf("unapproved profile directive: %s", fields[0])
		}
	}
	if remote == "" || protocol != "tcp" && protocol != "udp" && protocol != "tcp-client" {
		return Server{}, fmt.Errorf("missing relay transport")
	}
	if err := validateBlocks(blocks); err != nil {
		return Server{}, err
	}
	server.Protocol = protocol
	if protocol == "tcp" {
		server.Protocol = "tcp-client"
	}
	if server.CertificateOnly && blocks["cert"] == "" {
		return Server{}, fmt.Errorf("certificado de cliente obrigatório para autenticação por certificado")
	}
	server.Profile = renderProfile(server.Protocol, remote, blocks, options, server.CertificateOnly)
	return server, nil
}

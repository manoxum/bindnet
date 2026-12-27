package local

import (
	"bindnet/vpn-egress/internal/vpngate/relay"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// LocalProfile accepts a public profile already identified by the operator.
// Fixed options from our own exported profile are discarded, never executed.
func LocalProfile(raw string) (relay.Server, error) {
	var address string
	lines := []string{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if fields[0] == "remote" && len(fields) == 3 {
			// Provedores como o VPN Jantit dao um nome DNS: fixa-se o IPv4 publico
			// que ele resolve agora (o resto do pipeline so aceita IPs publicos).
			ip, err := resolvePublic(fields[1])
			if err != nil {
				return relay.Server{}, err
			}
			address = ip
			line = "remote " + ip + " " + fields[2]
		}
		if line == "script-security 0" || line == "route-nopull" || line == "route-noexec" || line == "auth-nocache" ||
			line == "block-ipv6" || fields[0] == "redirect-gateway" || fields[0] == "keepalive" ||
			fields[0] == "connect-retry-max" || fields[0] == "connect-timeout" || fields[0] == "dhcp-option" {
			continue
		}
		lines = append(lines, line)
	}
	server, err := relay.Profile(strings.Join(lines, "\n"), relay.Server{IP: address, Local: true})
	if err != nil {
		return relay.Server{}, err
	}
	hash := sha256.Sum256([]byte(server.IP + ":" + server.Port + "/" + server.Protocol))
	server.ID = fmt.Sprintf("local-%x", hash[:8])
	return server, nil
}

func ImportLocal(dir, raw string) (relay.Server, error) {
	server, err := LocalProfile(raw)
	if err != nil {
		return relay.Server{}, err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return relay.Server{}, err
	}
	file, err := os.CreateTemp(dir, ".profile-*")
	if err != nil {
		return relay.Server{}, err
	}
	defer os.Remove(file.Name())
	_, err = file.WriteString(server.Profile)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(file.Name(), filepath.Join(dir, server.ID+".ovpn"))
	}
	return server, err
}

func ReadLocal(dir string) ([]relay.Server, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil || len(entries) > 64 {
		return nil, fmt.Errorf("local profile directory unavailable or excessive")
	}
	servers := []relay.Server{}
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".ovpn") && !strings.HasSuffix(entry.Name(), ".json") || !entry.Type().IsRegular() {
			continue
		}
		file, err := os.Open(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, err
		}
		data, err := io.ReadAll(io.LimitReader(file, (128<<10)+1))
		file.Close()
		if err != nil || len(data) > 128<<10 {
			return nil, fmt.Errorf("local profile exceeds limit")
		}
		var server relay.Server
		if strings.HasSuffix(entry.Name(), ".json") {
			server, err = Account(data)
		} else {
			server, err = LocalProfile(string(data))
		}
		if err != nil {
			return nil, err
		}
		servers = append(servers, server)
	}
	return servers, nil
}

// lookupHost e trocado nos testes.
var lookupHost = func(host string) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return net.DefaultResolver.LookupHost(ctx, host)
}

// resolvePublic devolve o proprio IP (se ja for um) ou o 1.o IPv4 publico do nome.
func resolvePublic(host string) (string, error) {
	if _, err := netip.ParseAddr(host); err == nil {
		return host, nil
	}
	if len(host) > 253 || strings.ContainsAny(host, " /\\:") {
		return "", fmt.Errorf("invalid remote host")
	}
	addresses, err := lookupHost(host)
	if err != nil {
		return "", fmt.Errorf("could not resolve remote %q", host)
	}
	for _, text := range addresses {
		if ip, err := netip.ParseAddr(text); err == nil && relay.Public(ip) {
			return text, nil
		}
	}
	return "", fmt.Errorf("remote %q has no public IPv4 address", host)
}

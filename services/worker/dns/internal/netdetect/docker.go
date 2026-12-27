// Package netdetect descobre os IPs de rede do host relevantes ao
// dns-provider (gateways das bridges Docker, IPs de LAN/peer) e espera
// esses IPs existirem antes de abrir os sockets DNS.
package netdetect

import (
	"net"
	"sort"
	"strings"
)

// DiscoverDockerGateways devolve os IPv4 atribuidos as bridges Docker do
// host. O dns-provider roda em network_mode: host, entao essas interfaces
// aparecem no mesmo namespace de rede em que ele precisa abrir os sockets.
func DiscoverDockerGateways(exclude ...string) ([]string, error) {
	excluded := map[string]bool{}
	for _, ip := range exclude {
		if ip != "" {
			excluded[ip] = true
		}
	}

	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	seen := map[string]bool{}
	var gateways []string
	for _, iface := range ifaces {
		if !isDockerBridgeName(iface.Name) || iface.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ip := ipv4FromAddr(addr)
			if ip == "" || excluded[ip] || seen[ip] {
				continue
			}
			seen[ip] = true
			gateways = append(gateways, ip)
		}
	}
	sort.Strings(gateways)
	return gateways, nil
}

func isDockerBridgeName(name string) bool {
	return name == "docker0" || strings.HasPrefix(name, "br-")
}

// Package tunnels escolhe as zonas remotas que ganham tunel, gera o site do nginx de
// cada uma e guarda-as em mesh_tunnels, que o dns-provider le.
package tunnels

import (
	"net"
	"sort"
	"strings"

	"bindnet/backend/internal/meshtunnel/zones"
)

// hopIPs extrai os IPv4 dos canais (sem porta), sem repetir. So IPs entram
// na config do nginx: nada vindo da malha e escrito ali sem validacao.
func hopIPs(route RemoteRoute) []string {
	candidates := route.NextHops
	if len(candidates) == 0 {
		candidates = []string{route.NextHop}
	}
	seen := map[string]bool{}
	var ips []string
	for _, hop := range candidates {
		host := strings.TrimSpace(hop)
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		ip := net.ParseIP(host).To4()
		if ip == nil || seen[ip.String()] {
			continue
		}
		seen[ip.String()] = true
		ips = append(ips, ip.String())
	}
	// Ordem fixa: o nginx reparte em roda, e a ordem de preferencia do
	// dns-provider muda com as sondagens (recarregaria o nginx a toa).
	sort.Strings(ips)
	return ips
}

// Desired escolhe as zonas remotas que ganham tunel: rotas ativas de
// outros nos, dentro da malha e fora dos nomes deste no (ver scope), com
// pelo menos um canal IPv4 ou um gateway Pangolin valido. Um nome dentro de outra zona remota
// (flowcore.ahmed.bnet.com sob ahmed.bnet.com) e servido pelo site dessa
// zona e entra nos nomes do certificado dela.
func Desired(routes []RemoteRoute, allowed zones.Scope) []Tunnel {
	candidates := map[string]Tunnel{}
	for _, route := range routes {
		domain := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(route.Domain), "."))
		if route.Source == "self" || route.State != "ok" || !zones.DomainPattern.MatchString(domain) || !allowed.Allows(domain) {
			continue
		}
		hops := hopIPs(route)
		gateway := routeGateway(route, allowed)
		if len(hops) == 0 && gateway == "" {
			continue
		}
		candidates[domain] = Tunnel{Domain: domain, Owner: route.Owner, Hops: hops, Gateway: gateway}
	}
	// Cada nome fica com a zona remota mais larga que o contem.
	parentOf := func(domain string) string {
		labels := strings.Split(domain, ".")
		for i := len(labels) - 2; i >= 1; i-- {
			if _, ok := candidates[strings.Join(labels[i:], ".")]; ok {
				return strings.Join(labels[i:], ".")
			}
		}
		return domain
	}
	byZone := map[string]*Tunnel{}
	for domain := range candidates {
		zone := parentOf(domain)
		if byZone[zone] == nil {
			top := candidates[zone]
			byZone[zone] = &top
		}
		byZone[zone].Names = append(byZone[zone].Names, domain)
	}
	tunnels := make([]Tunnel, 0, len(byZone))
	for _, tunnel := range byZone {
		sort.Strings(tunnel.Names)
		tunnels = append(tunnels, *tunnel)
	}
	sort.Slice(tunnels, func(i, j int) bool { return tunnels[i].Domain < tunnels[j].Domain })
	return tunnels
}

// Package meshtunnel liga os nomes dos Bindnets remotos a um tunel local: o
// dns-provider responde a esses nomes com um IP deste no e o nginx local
// reparte cada pedido pelos canais (IPs) do no remoto, com o TLS terminado
// com a CA deste no (o browser nao precisa de confiar na CA do outro no).
// As rotas vem de discover_routes (escrita pelo dns-provider); cada zona
// remota ganha um site bindnet-tunnel-<zona> no nginx e uma linha em
// mesh_tunnels, que o dns-provider le para comecar a responder localmente.
package meshtunnel

import (
	"crypto/sha256"
	"encoding/hex"
	"net"
	"regexp"
	"sort"
	"strings"
)

// Tunnel e uma zona remota servida pelo nginx local. Names sao todos os
// nomes anunciados que o site cobre (a zona e os que estao dentro dela),
// para o certificado ter nome e *.nome de cada um: uma exposicao de zona
// do outro no (flowcore.ahmed.bnet.com) atende app.flowcore.ahmed.bnet.com,
// que *.ahmed.bnet.com nao cobre.
type Tunnel struct {
	Domain string   `json:"domain"`
	Owner  string   `json:"owner"`
	Hops   []string `json:"hops"`
	// Gateway e a entrada publica (Pangolin) do dono: o site usa-a quando
	// nenhum canal direto responde, ou sempre, quando nao ha canal direto.
	Gateway string   `json:"gateway,omitempty"`
	Names   []string `json:"names,omitempty"`
	// Pairing e o emparelhamento com o dono; Token vai no cabecalho
	// X-Bindnet-Pairing e PeerCA (caminho no nginx) verifica o TLS dos
	// canais diretos. Nunca saem na API.
	Pairing string `json:"pairing,omitempty"`
	Token   string `json:"-"`
	PeerCA  string `json:"-"`
}

type remoteRoute struct {
	Domain   string
	Owner    string
	OwnerFP  string
	NextHop  string
	NextHops []string
	Gateway  string
	Source   string
	State    string
}

var domainPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)

// hopIPs extrai os IPv4 dos canais (sem porta), sem repetir. So IPs entram
// na config do nginx: nada vindo da malha e escrito ali sem validacao.
func hopIPs(route remoteRoute) []string {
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

// desiredTunnels escolhe as zonas remotas que ganham tunel: rotas ativas de
// outros nos, dentro da malha e fora dos nomes deste no (ver scope), com
// pelo menos um canal IPv4 ou um gateway Pangolin valido. Um nome dentro de outra zona remota
// (flowcore.ahmed.bnet.com sob ahmed.bnet.com) e servido pelo site dessa
// zona e entra nos nomes do certificado dela.
func desiredTunnels(routes []remoteRoute, allowed scope) []Tunnel {
	candidates := map[string]Tunnel{}
	for _, route := range routes {
		domain := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(route.Domain), "."))
		if route.Source == "self" || route.State != "ok" || !domainPattern.MatchString(domain) || !allowed.allows(domain) {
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

// certificateDomains devolve nome e *.nome de cada nome coberto.
func certificateDomains(tunnel Tunnel) []string {
	names := tunnel.Names
	if len(names) == 0 {
		names = []string{tunnel.Domain}
	}
	domains := make([]string, 0, 2*len(names))
	for _, name := range names {
		domains = append(domains, name, "*."+name)
	}
	return domains
}

// certificateName identifica o certificado pelo conjunto de nomes: quando a
// cobertura muda (nova exposicao no outro no) sai um certificado novo, em
// vez de o antigo ser recusado por nao cobrir o nome novo.
func certificateName(tunnel Tunnel) string {
	sum := sha256.Sum256([]byte(strings.Join(certificateDomains(tunnel), ",")))
	return tunnel.Domain + "-" + hex.EncodeToString(sum[:4])
}

// Package zones decide como o dns-provider resolve cada nome: zona local
// (loopback persistente ou IP da view), proximo salto da malha, mesh
// desconhecido (NXDOMAIN) ou fora de qualquer zona (encaminhar).
package zones

import (
	"strings"

	"github.com/miekg/dns"

	"bindnet/dns-provider/internal/core"
)

type Kind int

const (
	None Kind = iota
	Local
	Remote      // dono e outro no da malha, rota conhecida -> proxy pro proximo salto
	MeshUnknown // dentro de DOMAINS, mas sem dono local nem rota -> NXDOMAIN
	// LocalWildcard: casou so pelo curinga de TLD local (ex.: qualquer
	// "*.local"), sem ser um host/zona/rota concreta conhecida. Views
	// host/container resolvem normal (loopback); a view do HOTSPOT devolve
	// NXDOMAIN - senao um cliente que reanexa o search-domain a um dominio
	// bloqueado ("xvideos.com" -> "xvideos.com.local") cairia no gateway/
	// painel em vez de falhar limpo. Ver dnsserver.
	LocalWildcard
	// Tunneled: dono e outro no da malha e ha tunel local ativo para a zona
	// (mesh_tunnels) -> responde com IP deste no (como um nome local) e o
	// nginx local reparte o pedido pelos canais do no remoto.
	Tunneled
)

// For decide como resolver um nome. Alem da zona/tipo, devolve os canais do
// proximo salto (por ordem de failover) quando kind == Remote - so nesse
// caso o valor e significativo.
func For(fqdn string, cfg *core.Config) (zone string, kind Kind, nextHops []string) {
	// Os quatro serviços desta instalação sempre pertencem ao nó local.
	switch strings.TrimSuffix(strings.ToLower(fqdn), ".") {
	case "bindnet.local.com", "admin.bindnet.local.com", "nginx.local.com":
		return fqdn, Local, nil
	}
	labels := dns.SplitDomainName(fqdn)
	if len(labels) == 0 {
		return fqdn, None, nil
	}

	name := strings.Join(labels, ".")
	if cfg.NginxHosts[name] {
		return name + ".", Local, nil
	}
	if zone, ok := SuffixZoneFor(labels, cfg.NginxZones); ok {
		return zone + ".", Local, nil
	}
	if zone, ok := SuffixZoneFor(labels, cfg.DomainZones); ok {
		if zone == name || IsConcreteOwnedDomainZone(zone) {
			return zone + ".", Local, nil
		}
	}
	if zone, route, ok := cfg.Routes.LookupSuffix(labels); ok {
		if route.Source == "self" {
			return zone + ".", Local, nil
		}
		if cfg.Tunneled(zone) {
			return zone + ".", Tunneled, route.Hops()
		}
		if hops := route.Hops(); len(hops) > 0 {
			return zone + ".", Remote, hops
		}
		return zone + ".", MeshUnknown, nil
	}
	// TLDs locais casam por sufixo em qualquer profundidade ("local",
	// "local.com", "a.b.local"), e um sufixo declarado explicitamente em
	// DNS_LOCAL_TLDS vence o fallback mesh-unknown de DOMAINS abaixo.
	if zone, ok := SuffixZoneFor(labels, cfg.TLDs); ok {
		return zone + ".", LocalWildcard, nil
	}
	if zone, ok := SuffixZoneFor(labels, cfg.DomainZones); ok {
		return zone + ".", MeshUnknown, nil
	}
	return labels[len(labels)-1] + ".", None, nil
}

func SuffixZoneFor(labels []string, domains map[string]bool) (string, bool) {
	for i := 0; i < len(labels); i++ {
		zone := strings.Join(labels[i:], ".")
		if domains[zone] {
			return zone, true
		}
	}
	return "", false
}

func IsConcreteOwnedDomainZone(zone string) bool {
	return strings.Contains(zone, ".")
}

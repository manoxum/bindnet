package routing

import (
	"sort"
	"strings"
	"time"

	"bindnet/dns-provider/internal/core"
	"bindnet/dns-provider/internal/zones"
)

// Own calcula quais dominios este no anuncia como dono direto
// (distancia 0): todo nome anunciado localmente via nginx-ui
// (NginxHosts/NginxZones) que tambem participa da malha (cai dentro de
// algum sufixo de DOMAINS). Recalculada a cada ciclo de poll - barato o
// suficiente pra nao precisar cachear.
func Own(cfg *core.Config) map[string]core.Route {
	owned := map[string]core.Route{}
	now := time.Now()

	addOwned := func(name string) {
		owned[name] = core.Route{
			Domain:           name,
			Owner:            cfg.NodeName,
			OwnerFingerprint: cfg.Fingerprint,
			OwnerGateway:     cfg.Gateway(),
			Distance:         0,
			Source:           "self",
			State:            core.StateOK,
			LastSeen:         now,
		}
	}

	addIfInMesh := func(name string) {
		if _, ok := zones.SuffixZoneFor(strings.Split(name, "."), cfg.DomainZones); !ok {
			return
		}
		addOwned(name)
	}
	for zone := range cfg.DomainZones {
		if zones.IsConcreteOwnedDomainZone(zone) {
			addOwned(zone)
		}
	}
	for host := range cfg.NginxHosts {
		addIfInMesh(host)
	}
	for zone := range cfg.NginxZones {
		addIfInMesh(zone)
	}
	// Servicos expostos pelo painel depois do arranque: o site nginx deles
	// nao estava em NginxHosts, mas tem de aparecer nos vizinhos.
	for _, name := range cfg.Exposed() {
		addIfInMesh(name)
	}
	return owned
}

func Domains(routes map[string]core.Route) []string {
	domains := make([]string, 0, len(routes))
	for domain := range routes {
		domains = append(domains, domain)
	}
	sort.Strings(domains)
	return domains
}

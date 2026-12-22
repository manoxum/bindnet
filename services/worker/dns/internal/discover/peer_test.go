package discover

import (
	"testing"

	"bindnet/dns-provider/internal/core"
)

func TestOwnRoutesAdvertisesConcreteDomainZones(t *testing.T) {
	cfg := &core.Config{
		DomainZones: map[string]bool{"costa.bnet": true, "bnet": true},
		NginxHosts:  map[string]bool{},
		NginxZones:  map[string]bool{},
		NodeName:    "Daniel Costa",
	}

	owned := ownRoutes(cfg)
	if _, ok := owned["costa.bnet"]; !ok {
		t.Fatalf("ownRoutes did not advertise concrete domain zone costa.bnet")
	}
	if _, ok := owned["bnet"]; ok {
		t.Fatalf("ownRoutes advertised broad mesh root bnet")
	}
}

func TestRouteDomainsUsesOwnedRoutes(t *testing.T) {
	cfg := &core.Config{
		DomainZones: map[string]bool{"costa.bnet": true, "bnet": true},
		NginxHosts:  map[string]bool{"test.costa.bnet": true},
		NginxZones:  map[string]bool{},
		NodeName:    "Daniel Costa",
	}

	domains := routeDomains(ownRoutes(cfg))
	if len(domains) != 2 || domains[0] != "costa.bnet" || domains[1] != "test.costa.bnet" {
		t.Fatalf("routeDomains(ownRoutes) = %v, want [costa.bnet test.costa.bnet]", domains)
	}
}

func TestOwnRoutesAdvertisesExposedServices(t *testing.T) {
	cfg := &core.Config{
		DomainZones: map[string]bool{"xcosta.bnet.com": true},
		NginxHosts:  map[string]bool{},
		NginxZones:  map[string]bool{},
		NodeName:    "Daniel Costa",
	}
	cfg.SetExposed([]string{"flowcore.xcosta.bnet.com", "fora.da.malha.com"})

	owned := ownRoutes(cfg)
	if route, ok := owned["flowcore.xcosta.bnet.com"]; !ok || route.Distance != 0 || route.Source != "self" {
		t.Fatalf("servico exposto nao foi anunciado como rota propria: %+v", owned)
	}
	if _, ok := owned["fora.da.malha.com"]; ok {
		t.Fatal("nome fora da zona da malha nao pode ser anunciado")
	}
}

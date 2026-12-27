package routing

import (
	"testing"

	"bindnet/dns-provider/internal/core"
	"bindnet/dns-provider/internal/discover/wire"
)

func TestOfferedRoutesOnlyOfferedOwnNames(t *testing.T) {
	cfg := &core.Config{DomainZones: map[string]bool{"xcosta.bnet.com": true}, NginxHosts: map[string]bool{"api.xcosta.bnet.com": true}, NodeName: "Daniel", Fingerprint: "fp-local", Routes: core.NewTable()}
	cfg.SetGateway("https://daniel.example.org")
	cfg.SetExposed([]string{"flowcore.xcosta.bnet.com"})
	cfg.Routes.Replace(map[string]core.Route{"ana.bnet.com": {Domain: "ana.bnet.com", Owner: "Ana", Distance: 1, Source: "10.0.0.9:8531"}})
	routes := Offered(cfg, core.Pairing{OfferEnabled: true, OfferServices: []string{"flowcore.xcosta.bnet.com"}})
	if len(routes) != 1 || routes[0].Domain != "flowcore.xcosta.bnet.com" || routes[0].OwnerGateway != "https://daniel.example.org" {
		t.Fatalf("offeredRoutes = %+v", routes)
	}
	if routes := Offered(cfg, core.Pairing{OfferEnabled: false, OfferServices: []string{"flowcore.xcosta.bnet.com"}}); len(routes) != 0 {
		t.Fatalf("sem oferta nada sai: %+v", routes)
	}
}

func TestOfferedByPeerRejectsTransitAndUnoffered(t *testing.T) {
	p := core.Pairing{PeerFingerprint: "fp-ahmed", PeerOfferServices: []string{"flowcore.ahmed.bnet.com"}}
	got := OfferedByPeer(p, []wire.AdvertisedRoute{
		{Domain: "flowcore.ahmed.bnet.com", OwnerFingerprint: "fp-ahmed"},
		{Domain: "outro.ahmed.bnet.com", OwnerFingerprint: "fp-ahmed"},
		{Domain: "ana.bnet.com", OwnerFingerprint: "fp-ana", Distance: 1},
		{Domain: "flowcore.ahmed.bnet.com", OwnerFingerprint: "fp-falso"},
	})
	if len(got) != 1 || got[0].Domain != "flowcore.ahmed.bnet.com" || got[0].OwnerFingerprint != "fp-ahmed" {
		t.Fatalf("offeredByPeer = %+v", got)
	}
}

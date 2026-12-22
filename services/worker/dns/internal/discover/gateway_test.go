package discover

import (
	"testing"
	"time"

	"bindnet/dns-provider/internal/core"
)

func TestDiscoverURLForDirectAndGatewayPeers(t *testing.T) {
	if got := discoverURL("10.0.0.2:8531", "/discover/info", ""); got != "http://10.0.0.2:8531/discover/info" {
		t.Fatalf("direct peer url = %q", got)
	}
	if got := discoverURL("https://ahmed.example.org/", "/discover/routes", "fp 1"); got != "https://ahmed.example.org/_bindnet/discover/routes?from=fp+1" {
		t.Fatalf("gateway peer url = %q", got)
	}
}

func TestOfferedRoutesOnlyOfferedOwnNames(t *testing.T) {
	cfg := &core.Config{DomainZones: map[string]bool{"xcosta.bnet.com": true}, NginxHosts: map[string]bool{"api.xcosta.bnet.com": true}, NodeName: "Daniel", Fingerprint: "fp-local", Routes: core.NewTable()}
	cfg.SetGateway("https://daniel.example.org")
	cfg.SetExposed([]string{"flowcore.xcosta.bnet.com"})
	cfg.Routes.Replace(map[string]core.Route{"ana.bnet.com": {Domain: "ana.bnet.com", Owner: "Ana", Distance: 1, Source: "10.0.0.9:8531"}})
	routes := offeredRoutes(cfg, core.Pairing{OfferEnabled: true, OfferServices: []string{"flowcore.xcosta.bnet.com"}})
	if len(routes) != 1 || routes[0].Domain != "flowcore.xcosta.bnet.com" || routes[0].OwnerGateway != "https://daniel.example.org" {
		t.Fatalf("offeredRoutes = %+v", routes)
	}
	if routes := offeredRoutes(cfg, core.Pairing{OfferEnabled: false, OfferServices: []string{"flowcore.xcosta.bnet.com"}}); len(routes) != 0 {
		t.Fatalf("sem oferta nada sai: %+v", routes)
	}
}

func TestOfferedByPeerRejectsTransitAndUnoffered(t *testing.T) {
	p := core.Pairing{PeerFingerprint: "fp-ahmed", PeerOfferServices: []string{"flowcore.ahmed.bnet.com"}}
	got := offeredByPeer(p, []advertisedRoute{
		{Domain: "flowcore.ahmed.bnet.com", OwnerFingerprint: "fp-ahmed"},
		{Domain: "outro.ahmed.bnet.com", OwnerFingerprint: "fp-ahmed"},
		{Domain: "ana.bnet.com", OwnerFingerprint: "fp-ana", Distance: 1},
		{Domain: "flowcore.ahmed.bnet.com", OwnerFingerprint: "fp-falso"},
	})
	if len(got) != 1 || got[0].Domain != "flowcore.ahmed.bnet.com" || got[0].OwnerFingerprint != "fp-ahmed" {
		t.Fatalf("offeredByPeer = %+v", got)
	}
}

func TestSignedRequestVerifies(t *testing.T) {
	p := core.Pairing{ID: "id-1", SharedKey: "00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff"}
	req, err := signedRequest("https://ahmed.example.org", "/discover/routes", p)
	if err != nil {
		t.Fatal(err)
	}
	if req.URL.Path != "/_bindnet/discover/routes" {
		t.Fatalf("path = %s", req.URL.Path)
	}
	if err := core.VerifyRequest(p.SharedKey, "GET", "/discover/routes", req.Header.Get(core.HeaderTimestamp), req.Header.Get(core.HeaderSignature), nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := core.VerifyRequest(p.SharedKey, "GET", "/discover/info", req.Header.Get(core.HeaderTimestamp), req.Header.Get(core.HeaderSignature), nil, time.Now()); err == nil {
		t.Fatal("assinatura de outro caminho aceite")
	}
}

func TestMergeKeepsOnlyValidOwnerGateway(t *testing.T) {
	cfg := &core.Config{NodeName: "Daniel", RemoteMode: "auto", DomainZones: map[string]bool{"xcosta.bnet.com": true}}
	updated := map[string]core.Route{}
	mergeAdvertised(cfg, updated, "https://ahmed.example.org", "fp-ahmed", []advertisedRoute{
		{Domain: "ahmed.bnet.com", Owner: "Ahmed", Distance: 0, OwnerGateway: "https://ahmed.example.org"},
		{Domain: "ana.bnet.com", Owner: "Ana", Distance: 1, OwnerGateway: "https://intranet.ana.bnet.com"},
	}, []string{"https://ahmed.example.org"})
	if got := updated["ahmed.bnet.com"]; got.OwnerGateway != "https://ahmed.example.org" || got.ViaFingerprint != "fp-ahmed" {
		t.Fatalf("gateway not kept: %+v", got)
	}
	if got := updated["ana.bnet.com"]; got.OwnerGateway != "" {
		t.Fatalf("gateway inside the mesh accepted: %+v", got)
	}
}

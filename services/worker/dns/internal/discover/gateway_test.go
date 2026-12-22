package discover

import (
	"testing"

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

func TestOwnRoutesCarryLocalGateway(t *testing.T) {
	cfg := &core.Config{DomainZones: map[string]bool{"xcosta.bnet.com": true}, NodeName: "Daniel", Fingerprint: "fp-local", Routes: core.NewTable()}
	cfg.SetGateway("https://daniel.example.org")
	routes := advertisedRoutesFor(cfg, "", "")
	if len(routes) != 1 || routes[0].OwnerGateway != "https://daniel.example.org" {
		t.Fatalf("own route without gateway: %+v", routes)
	}
}

func TestSplitHorizonByRequesterFingerprint(t *testing.T) {
	cfg := &core.Config{DomainZones: map[string]bool{}, NodeName: "Daniel", Routes: core.NewTable()}
	cfg.Routes.Replace(map[string]core.Route{
		"ahmed.bnet.com": {Domain: "ahmed.bnet.com", Owner: "Ahmed", Source: "https://ahmed.example.org", ViaFingerprint: "fp-ahmed", Distance: 1},
		"ana.bnet.com":   {Domain: "ana.bnet.com", Owner: "Ana", Source: "10.0.0.9:8531", ViaFingerprint: "fp-ana", Distance: 1},
	})
	routes := advertisedRoutesFor(cfg, "172.18.0.5", "fp-ahmed")
	if len(routes) != 1 || routes[0].Domain != "ana.bnet.com" {
		t.Fatalf("route learned from the requester was sent back: %+v", routes)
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

package routing

import (
	"testing"

	"bindnet/dns-provider/internal/core"
	"bindnet/dns-provider/internal/discover/wire"
)

func TestMergeAdvertisedManualRemoteModeSkipsIndirectRoutes(t *testing.T) {
	cfg := &core.Config{NodeName: "local", RemoteMode: "manual"}
	updated := map[string]core.Route{}

	Merge(cfg, updated, "10.0.0.2:8531", "", []wire.AdvertisedRoute{
		{Domain: "direct.bnet", Owner: "direct", Distance: 0},
		{Domain: "remote.bnet", Owner: "remote", Distance: 1},
	}, nil)

	if _, ok := updated["direct.bnet"]; !ok {
		t.Fatalf("direct route was not learned")
	}
	if _, ok := updated["remote.bnet"]; ok {
		t.Fatalf("indirect route was learned while DISCOVER_REMOTE_ROUTES=manual")
	}
}

func TestMergeAdvertisedAutoRemoteModeLearnsIndirectRoutes(t *testing.T) {
	cfg := &core.Config{NodeName: "local", RemoteMode: "auto"}
	updated := map[string]core.Route{}

	Merge(cfg, updated, "10.0.0.2:8531", "", []wire.AdvertisedRoute{
		{Domain: "remote.bnet", Owner: "remote", Distance: 1},
	}, nil)

	if _, ok := updated["remote.bnet"]; !ok {
		t.Fatalf("indirect route was not learned while DISCOVER_REMOTE_ROUTES=auto")
	}
}

func TestMergeAdvertisedSkipsOwnFingerprint(t *testing.T) {
	cfg := &core.Config{NodeName: "Daniel Costa", Fingerprint: "local-fp", RemoteMode: "auto"}
	updated := map[string]core.Route{}

	Merge(cfg, updated, "10.0.0.2:8531", "", []wire.AdvertisedRoute{
		{Domain: "costa.bnet", Owner: "Daniel Costa", OwnerFingerprint: "local-fp", Distance: 1},
	}, nil)

	if _, ok := updated["costa.bnet"]; ok {
		t.Fatalf("own fingerprint was learned as a remote route")
	}
}

func TestMergeKeepsOnlyValidOwnerGateway(t *testing.T) {
	cfg := &core.Config{NodeName: "Daniel", RemoteMode: "auto", DomainZones: map[string]bool{"xcosta.bnet.com": true}}
	updated := map[string]core.Route{}
	Merge(cfg, updated, "https://ahmed.example.org", "fp-ahmed", []wire.AdvertisedRoute{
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

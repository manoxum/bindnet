package steering

import (
	"testing"

	"bindnet/backend/internal/vpn/policies"
	"bindnet/backend/internal/vpn/store"
)

func TestComputeStatesOverrideBeatsDefault(t *testing.T) {
	settings := store.Settings{Enabled: true, DefaultPolicy: policies.Policy{Mode: "automatic"}, DNS: "1.1.1.1"}
	overrides := map[string]policies.Policy{"aa:aa:aa:aa:aa:01": {Mode: "direct"}, "aa:aa:aa:aa:aa:02": {Mode: "countries", Countries: []string{"JP"}}}
	clients := []LiveClient{{"aa:aa:aa:aa:aa:01", "10.91.2.5"}, {"aa:aa:aa:aa:aa:02", "10.91.2.6"}, {"aa:aa:aa:aa:aa:03", "10.91.2.7"}}
	states, wanted := computeStates(settings, overrides, nil, clients)
	if len(wanted) != 2 || wanted[0].IP != "10.91.2.6" || wanted[1].Policy.Mode != "automatic" {
		t.Fatalf("wanted: %+v", wanted)
	}
	if states[0].Source != "device" || states[0].Policy.UsesVPN() || states[2].Source != "default" {
		t.Fatalf("states: %+v", states)
	}
}

func TestComputeStatesDisabledSteersNobody(t *testing.T) {
	settings := store.Settings{Enabled: false, DefaultPolicy: policies.Policy{Mode: "automatic"}}
	states, wanted := computeStates(settings, map[string]policies.Policy{"m": {Mode: "automatic"}}, nil, []LiveClient{{"m", "10.91.2.5"}})
	if len(wanted) != 0 || states[0].Source != "off" {
		t.Fatalf("VPN desligada nao encaminha: %+v %+v", states, wanted)
	}
}

func TestComputeStatesResolvesDynamicAndBlocksMissing(t *testing.T) {
	settings := store.Settings{Enabled: true, DefaultPolicy: policies.Policy{Mode: "direct"}, DNS: "1.1.1.1"}
	dyn := map[string]policies.DynamicProfile{"dyn-0123456789ab": {ID: "dyn-0123456789ab", Sources: []policies.Source{{Kind: "country", Value: "JP"}}}}
	overrides := map[string]policies.Policy{
		"aa:aa:aa:aa:aa:01": {Mode: "dynamic", DynamicID: "dyn-0123456789ab"},
		"aa:aa:aa:aa:aa:02": {Mode: "dynamic", DynamicID: "dyn-ffffffffffff"},
	}
	states, wanted := computeStates(settings, overrides, dyn, []LiveClient{{"aa:aa:aa:aa:aa:01", "10.91.2.5"}, {"aa:aa:aa:aa:aa:02", "10.91.2.6"}})
	if len(wanted) != 1 || wanted[0].Policy.Mode != "ordered" || wanted[0].IP != "10.91.2.5" {
		t.Fatalf("%+v", wanted)
	}
	if states[1].Error == "" || states[1].Slot != -1 {
		t.Fatalf("perfil removido devia ficar bloqueado: %+v", states[1])
	}
}

package policy

import (
	"fmt"
	"sort"
	"testing"

	"bindnet/backend/internal/hotspot/store/commstore"
)

// Cenario base dos testes: A1/A2 no perfil "a", B1 no perfil "b", cada
// um com IP proprio. Os casos exercitam as modalidades de isolamento e
// o casamento L4 (protocolo/portas) do firewall.
var isolationTestClients = []Client{
	{MAC: "aa:aa:aa:aa:aa:01", IP: "192.168.12.11"},
	{MAC: "aa:aa:aa:aa:aa:02", IP: "192.168.12.12"},
	{MAC: "bb:bb:bb:bb:bb:01", IP: "192.168.12.21"},
}

var isolationTestProfiles = map[string]string{
	"aa:aa:aa:aa:aa:01": "profile-a",
	"aa:aa:aa:aa:aa:02": "profile-a",
	"bb:bb:bb:bb:bb:01": "profile-b",
}

func ref(value string) *string { return &value }

func commRule(sourceKind, sourceRef, targetKind string, targetRef *string, direction, action string) commstore.CommRule {
	return commstore.CommRule{
		Zone:       commstore.CommZoneClients,
		SourceKind: sourceKind, SourceRef: sourceRef,
		TargetKind: targetKind, TargetRef: targetRef,
		Direction: direction, Protocol: commstore.CommProtocolAny, Action: action, Enabled: true,
	}
}

// effectiveAllowed reduz as entradas compiladas ao que de fato passa: o
// worker instala em ordem e o iptables casa a PRIMEIRA regra de cada
// par (mac -> ip), entao a primeira entrada de cada par decide.
func effectiveAllowed(pairs []PairRule) []string {
	first := map[string]string{}
	order := []string{}
	for _, pair := range pairs {
		key := pair.MAC + ">" + pair.IP
		if _, seen := first[key]; !seen {
			first[key] = pair.Action
			order = append(order, key)
		}
	}
	allowed := []string{}
	for _, key := range order {
		if first[key] == commstore.CommActionAllow {
			allowed = append(allowed, key)
		}
	}
	sort.Strings(allowed)
	return allowed
}

func assertAllowed(t *testing.T, got []PairRule, want ...string) {
	t.Helper()
	sort.Strings(want)
	if want == nil {
		want = []string{}
	}
	allowed := effectiveAllowed(got)
	if fmt.Sprint(allowed) != fmt.Sprint(want) {
		t.Fatalf("pares permitidos = %v, esperado %v", allowed, want)
	}
}

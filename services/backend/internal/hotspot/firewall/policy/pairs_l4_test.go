package policy

import (
	"testing"

	"bindnet/backend/internal/hotspot/store/commstore"
	"bindnet/backend/internal/hotspot/store/profilestore"
)

// Regras de outras zonas (wan/local) nao entram na compilacao da zona
// clients - so o worker de cada zona as consome.
func TestIsolationIgnoresNonClientZoneRules(t *testing.T) {
	rule := commRule(commstore.CommEndpointProfile, "profile-a", commstore.CommEndpointProfile, ref("profile-a"), commstore.CommDirectionBoth, commstore.CommActionAllow)
	rule.Zone = commstore.CommZoneWAN
	got := CompilePairs(isolationTestClients, isolationTestProfiles, map[string]bool{}, []commstore.CommRule{rule})
	assertAllowed(t, got)
}

func TestIsolationUnknownMACFallsBackToDefaultProfile(t *testing.T) {
	clients := []Client{
		{MAC: "cc:cc:cc:cc:cc:01", IP: "192.168.12.31"},
		{MAC: "cc:cc:cc:cc:cc:02", IP: "192.168.12.32"},
	}
	got := CompilePairs(clients, map[string]string{},
		map[string]bool{profilestore.DefaultProfileID: true}, nil)
	assertAllowed(t, got,
		"cc:cc:cc:cc:cc:01>192.168.12.32",
		"cc:cc:cc:cc:cc:02>192.168.12.31")
}

func TestIsolationTargetWithoutIPSkipped(t *testing.T) {
	clients := []Client{
		{MAC: "aa:aa:aa:aa:aa:01", IP: "192.168.12.11"},
		{MAC: "aa:aa:aa:aa:aa:02", IP: ""},
	}
	got := CompilePairs(clients, isolationTestProfiles,
		map[string]bool{"profile-a": true}, nil)
	assertAllowed(t, got, "aa:aa:aa:aa:aa:02>192.168.12.11")
}

// L4: uma regra tcp/443 entre A1 e A2 produz uma entrada ACCEPT restrita
// a esse protocolo/porta (o resto cai no DROP default do chain).
func TestIsolationL4AllowScopedToPort(t *testing.T) {
	rules := []commstore.CommRule{
		{
			Zone:       commstore.CommZoneClients,
			SourceKind: commstore.CommEndpointDevice, SourceRef: "aa:aa:aa:aa:aa:01",
			TargetKind: commstore.CommEndpointDevice, TargetRef: ref("aa:aa:aa:aa:aa:02"),
			Direction: commstore.CommDirectionTo, Protocol: commstore.CommProtocolTCP, DstPorts: ref("443"),
			Action: commstore.CommActionAllow, Enabled: true,
		},
	}
	got := CompilePairs(isolationTestClients, isolationTestProfiles, map[string]bool{}, rules)
	var found *PairRule
	for i := range got {
		if got[i].MAC == "aa:aa:aa:aa:aa:01" && got[i].IP == "192.168.12.12" {
			found = &got[i]
			break
		}
	}
	if found == nil {
		t.Fatal("esperava entrada A1 -> A2")
	}
	if found.Protocol != commstore.CommProtocolTCP || found.DstPorts != "443" || found.Action != commstore.CommActionAllow {
		t.Fatalf("entrada L4 = %+v, esperado tcp/443 allow", *found)
	}
}

// L4 precedencia: "deny udp" (L4 mais especifico) fica ANTES de
// "allow any" para o mesmo par - o worker instala nessa ordem e o
// iptables casa a primeira, bloqueando so udp e liberando o resto.
func TestIsolationL4SpecificDenyOrderedBeforeBroadAllow(t *testing.T) {
	rules := []commstore.CommRule{
		commRule(commstore.CommEndpointDevice, "aa:aa:aa:aa:aa:01", commstore.CommEndpointDevice, ref("aa:aa:aa:aa:aa:02"), commstore.CommDirectionTo, commstore.CommActionAllow),
		{
			Zone:       commstore.CommZoneClients,
			SourceKind: commstore.CommEndpointDevice, SourceRef: "aa:aa:aa:aa:aa:01",
			TargetKind: commstore.CommEndpointDevice, TargetRef: ref("aa:aa:aa:aa:aa:02"),
			Direction: commstore.CommDirectionTo, Protocol: commstore.CommProtocolUDP,
			Action: commstore.CommActionDeny, Enabled: true,
		},
	}
	got := CompilePairs(isolationTestClients, isolationTestProfiles, map[string]bool{}, rules)
	var pairEntries []PairRule
	for _, entry := range got {
		if entry.MAC == "aa:aa:aa:aa:aa:01" && entry.IP == "192.168.12.12" {
			pairEntries = append(pairEntries, entry)
		}
	}
	if len(pairEntries) != 2 {
		t.Fatalf("esperava 2 entradas para A1->A2, veio %d: %+v", len(pairEntries), pairEntries)
	}
	if pairEntries[0].Action != commstore.CommActionDeny || pairEntries[0].Protocol != commstore.CommProtocolUDP {
		t.Fatalf("primeira entrada deveria ser deny udp, veio %+v", pairEntries[0])
	}
	if pairEntries[1].Action != commstore.CommActionAllow || pairEntries[1].Protocol != commstore.CommProtocolAny {
		t.Fatalf("segunda entrada deveria ser allow any, veio %+v", pairEntries[1])
	}
}

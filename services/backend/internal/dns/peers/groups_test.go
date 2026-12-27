package peers

import (
	"reflect"
	"testing"
)

func TestGroupDiscoveredPeersMergesSameFingerprint(t *testing.T) {
	peers := []discoveredPeer{
		{Address: "10.234.2.140:8531", NodeName: "Ahmed Jorge", Fingerprint: "33d9", Domains: []string{"ahmed.bnet"}, LastSeenAt: "2026-12-22T10:00:00Z"},
		{Address: "10.234.2.115:8531", NodeName: "Ahmed Jorge", Fingerprint: "e656", Domains: []string{"ahmed.bnet"}},
		{Address: "192.168.15.1:8531", NodeName: "Ahmed Jorge", Fingerprint: "33d9", Domains: []string{"ahmed.bnet", "extra.bnet"}, LastSeenAt: "2026-12-22T10:00:05Z"},
	}

	groups := groupDiscoveredPeers(peers, "")
	if len(groups) != 2 {
		t.Fatalf("esperava 2 servidores (fingerprints distintos), veio %d: %+v", len(groups), groups)
	}
	var merged discoveredPeer
	for _, group := range groups {
		if group.Fingerprint == "33d9" {
			merged = group
		}
	}
	if want := []string{"10.234.2.140:8531", "192.168.15.1:8531"}; !reflect.DeepEqual(merged.Addresses, want) {
		t.Fatalf("enderecos = %v, esperava %v", merged.Addresses, want)
	}
	if merged.Address != "10.234.2.140:8531" {
		t.Fatalf("endereco principal = %q", merged.Address)
	}
	if want := []string{"ahmed.bnet", "extra.bnet"}; !reflect.DeepEqual(merged.Domains, want) {
		t.Fatalf("dominios = %v, esperava %v", merged.Domains, want)
	}
	if merged.LastSeenAt != "2026-12-22T10:00:05Z" {
		t.Fatalf("lastSeenAt = %q", merged.LastSeenAt)
	}
}

func TestGroupDiscoveredPeersDropsLocalNodeAndKeepsUnidentified(t *testing.T) {
	peers := []discoveredPeer{
		{Address: "10.0.0.5:8531", NodeName: "eu", Fingerprint: "local"},
		{Address: "10.0.0.7:8531", NodeName: "10.0.0.7:8531"},
		{Address: "10.0.0.8:8531", NodeName: "10.0.0.8:8531"},
	}

	groups := groupDiscoveredPeers(peers, "local")
	if len(groups) != 2 {
		t.Fatalf("esperava 2 peers sem fingerprint e sem o no local, veio %+v", groups)
	}
	for _, group := range groups {
		if len(group.Addresses) != 1 || group.Addresses[0] != group.Address {
			t.Fatalf("peer sem fingerprint nao pode ser fundido: %+v", group)
		}
	}
}

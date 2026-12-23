package providers

import (
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestProviderPreferencesPersistAndDisabledDiscoveryDoesNotNeedNetwork(t *testing.T) {
	root := t.TempDir()
	for _, id := range []string{"vpngate", "vpnbook"} {
		row, err := SetEnabled(root, id, false)
		if err != nil || row.Enabled {
			t.Fatalf("disable %s: %v", id, err)
		}
	}
	rows, err := List(root)
	if err != nil || len(rows) != 4 || rows[0].Enabled || rows[1].Enabled || rows[2].Enabled || rows[3].Enabled {
		t.Fatalf("persisted settings: %+v %v", rows, err)
	}
	info, err := os.Stat(filepath.Join(root, "providers.json"))
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("private preferences: %v", err)
	}
	servers, err := DiscoverEnabled(context.Background(), root)
	if err != nil || len(servers) != 0 {
		t.Fatalf("disabled discovery: %v", err)
	}
	if _, err := SetEnabled(root, "arbitrary-feed", true); err == nil {
		t.Fatal("unknown public provider accepted")
	}
}

func TestProviderFilterPreservesManualProfilesAndTheirPrivateConfiguration(t *testing.T) {
	root := t.TempDir()
	if _, err := SetEnabled(root, "vpngate", false); err != nil {
		t.Fatal(err)
	}
	rows := []vpngate.Server{{ID: "feed"}, {ID: "book", Provider: "vpnbook"},
		{ID: "manual", Local: true, Profile: "private", Password: "secret"},
		{ID: "upload-one", Local: true, Provider: "uploaded"}}
	allowed, err := Filter(root, rows)
	if err != nil || len(allowed) != 3 || allowed[1] != rows[2] {
		t.Fatalf("filter changed explicit profile: %+v %v", allowed, err)
	}
	if err := os.WriteFile(filepath.Join(root, "providers.json"), []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	allowed, err = Filter(root, rows)
	if err == nil || len(allowed) != 2 || allowed[0] != rows[2] {
		t.Fatal("invalid public preferences affected private profiles or allowed public feed")
	}
	if Allowed(root, rows[0]) || !Allowed(root, rows[2]) {
		t.Fatal("fail-closed policy mismatch")
	}
}

func TestNewProvidersDefaultOffAndOldPreferencesRemainValid(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "providers.json"), []byte(`{"vpngate":false,"vpnbook":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	rows, err := List(root)
	if err != nil || len(rows) != 4 || rows[0].Enabled || !rows[1].Enabled || rows[2].Enabled || rows[3].Enabled {
		t.Fatal("existing preferences or conservative defaults changed")
	}
	for _, id := range []string{"riseup", "coopvpn"} {
		row, err := SetEnabled(root, id, true)
		if err != nil || !row.Enabled || row.Name == id {
			t.Fatalf("provider toggle failed: %s %v", id, err)
		}
		if !Allowed(root, vpngate.Server{Provider: id}) {
			t.Fatalf("enabled provider %s still blocked", id)
		}
		if _, err := SetEnabled(root, id, false); err != nil {
			t.Fatal(err)
		}
		if Allowed(root, vpngate.Server{Provider: id}) {
			t.Fatalf("disabled provider %s still allowed", id)
		}
	}
}

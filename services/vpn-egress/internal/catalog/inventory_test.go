package catalog

import (
	"bindnet/vpn-egress/internal/vpngate"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestInventoryIsSafeAndOnlyLiveWorkerCanClaimHealthy(t *testing.T) {
	root := t.TempDir()
	now := time.Now().UTC()
	pool := vpngate.Pool{UpdatedAt: now, Records: []vpngate.Record{
		{Server: vpngate.Server{ID: "relay", IP: "8.8.8.8", Country: "CA", Port: "443", Profile: "PRIVATE-CONFIG", Password: "PRIVATE-PASSWORD"}, Healthy: true, CheckedAt: now.Add(-2 * VerifiedFor)},
		{Server: vpngate.Server{ID: "upload-one", Provider: "uploaded", Profile: "PRIVATE-UPLOAD"}},
	}}
	if err := pool.Save(filepath.Join(root, "pool.json")); err != nil {
		t.Fatal(err)
	}
	store := New(root)
	rows := store.Servers(map[string]any{})
	if len(rows) != 1 || rows[0].Healthy || !rows[0].Enabled {
		t.Fatalf("stale cached health was treated as verified: %+v", rows)
	}
	status := map[string]any{"workers": []map[string]any{{"servers": []map[string]any{
		{"id": "relay", "provider": "vpngate", "ip": "8.8.8.8", "country": "CA", "healthy": true, "checkedAt": now},
		{"id": "upload-one", "healthy": true},
	}}}}
	rows = store.Servers(status)
	if len(rows) != 1 || !rows[0].Healthy {
		t.Fatalf("verified worker absent: %+v", rows)
	}
	data, _ := json.Marshal(rows)
	if strings.Contains(string(data), "PRIVATE") || strings.Contains(string(data), "password") || strings.Contains(string(data), "profile") {
		t.Fatal("inventory leaked private configuration")
	}
	if _, err := store.SetProvider("vpngate", false); err != nil {
		t.Fatal(err)
	}
	rows = store.Servers(status)
	if rows[0].Enabled || !rows[0].Healthy || store.ServerExists("relay", status) {
		t.Fatal("disabling feed should preserve live health but prevent future selection")
	}
}

func TestRetryClearsCooldownWithoutInventingSuccessfulProbe(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	pool := vpngate.Pool{UpdatedAt: now, Records: []vpngate.Record{{Server: vpngate.Server{ID: "relay"}, CheckedAt: now, RetryAt: now.Add(time.Hour), Failures: 2, Error: "probe failed"}}}
	path := filepath.Join(root, "pool.json")
	if err := pool.Save(path); err != nil {
		t.Fatal(err)
	}
	store := New(root)
	found, err := store.Retry("relay")
	if err != nil || !found {
		t.Fatalf("retry: %v", err)
	}
	record := vpngate.Load(path).Records[0]
	if !record.RetryAt.IsZero() || record.Healthy || record.Failures != 2 || !record.CheckedAt.Equal(now) {
		t.Fatalf("retry altered evidence: %+v", record)
	}
	if found, _ := store.Retry("unknown"); found {
		t.Fatal("unknown candidate retried")
	}
}

func TestRecentProbeResultCountsAsVerified(t *testing.T) {
	root := t.TempDir()
	store := New(root)
	pool := vpngate.Pool{UpdatedAt: time.Now(), Records: []vpngate.Record{{Server: vpngate.Server{ID: "jp", IP: "219.100.37.1", Country: "JP", Port: "443"}}}}
	if err := pool.Save(filepath.Join(root, "pool.json")); err != nil {
		t.Fatal(err)
	}
	if rows := store.Servers(nil); rows[0].Healthy {
		t.Fatal("untested server reported healthy")
	}
	if ok, err := store.RecordTest("jp", true, "", time.Now()); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if rows := store.Servers(nil); !rows[0].Healthy {
		t.Fatalf("fresh probe not shown as working: %+v", rows)
	}
}

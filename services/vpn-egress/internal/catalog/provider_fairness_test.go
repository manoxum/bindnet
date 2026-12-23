package catalog

import (
	"bindnet/vpn-egress/internal/vpngate"
	"path/filepath"
	"testing"
	"time"
)

func TestPendingReservesATestForEachEnabledProvider(t *testing.T) {
	root := t.TempDir()
	store := New(root)
	for _, id := range []string{"riseup", "coopvpn"} {
		if _, err := store.SetProvider(id, true); err != nil {
			t.Fatal(err)
		}
	}
	pool := vpngate.Pool{UpdatedAt: time.Now(), Records: []vpngate.Record{
		{Server: vpngate.Server{ID: "gate-best", Score: 100}},
		{Server: vpngate.Server{ID: "gate-second", Score: 99}},
		{Server: vpngate.Server{ID: "book", Provider: "vpnbook", Score: 90}},
		{Server: vpngate.Server{ID: "riseup", Provider: "riseup"}},
		{Server: vpngate.Server{ID: "coop", Provider: "coopvpn"}},
	}}
	if err := pool.Save(filepath.Join(root, "pool.json")); err != nil {
		t.Fatal(err)
	}
	ids := store.Pending(4, time.Hour, time.Now())
	seen := map[string]bool{}
	for _, id := range ids {
		seen[id] = true
	}
	if len(ids) != 4 || !seen["gate-best"] || !seen["book"] || !seen["riseup"] || !seen["coop"] {
		t.Fatalf("provider starved: %v", ids)
	}
}

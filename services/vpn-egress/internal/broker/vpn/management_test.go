package vpn

import (
	"bindnet/vpn-egress/internal/catalog"
	"bindnet/vpn-egress/internal/selection"
	"bindnet/vpn-egress/internal/vpngate"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestManagementRoutesPersistProviderPreferencesAndRetryWithoutFakingHealth(t *testing.T) {
	root := t.TempDir()
	pool := vpngate.Pool{UpdatedAt: time.Now(), Records: []vpngate.Record{{Server: vpngate.Server{ID: "relay", IP: "8.8.8.8", Profile: "PRIVATE-CONFIG", Password: "PRIVATE-PASSWORD"}, RetryAt: time.Now().Add(time.Hour), Failures: 3}}}
	if err := pool.Save(filepath.Join(root, "pool.json")); err != nil {
		t.Fatal(err)
	}
	g := &managementStub{store: catalog.New(root)}
	h := New(g, nil)
	w := call(h, "GET", "/vpn/overview", nil)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"ip":"8.8.8.8"`) || strings.Contains(w.Body.String(), "PRIVATE") {
		t.Fatalf("safe overview: %d %s", w.Code, w.Body.String())
	}
	w = call(h, "POST", "/vpn/servers/unknown/retry", map[string]any{})
	if w.Code != 404 {
		t.Fatal("unknown server retried", w.Code)
	}
	w = call(h, "POST", "/vpn/servers/relay/retry", map[string]any{})
	record := vpngate.Load(filepath.Join(root, "pool.json")).Records[0]
	if w.Code != 200 || record.Healthy || !record.RetryAt.IsZero() || record.Failures != 3 {
		t.Fatal("retry altered probe evidence", w.Code, record)
	}
	for _, provider := range []string{"vpngate", "vpnbook"} {
		w = call(h, "POST", "/vpn/providers/"+provider, map[string]bool{"enabled": false})
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	w = call(h, "POST", "/vpn/providers/refresh", map[string]any{})
	if w.Code != 200 {
		t.Fatal("disabled provider discovery failed", w.Code, w.Body.String())
	}
}

func TestWorkerControlsRequireObservedGenerationAndRejectStaleActions(t *testing.T) {
	g := &managementStub{store: catalog.New(t.TempDir()), workerID: "worker-nonce-1", generation: 7}
	h := New(g, nil)
	for _, row := range []struct {
		path string
		body any
		want int
	}{
		{"rotate", map[string]any{}, 422},
		{"rotate", map[string]any{"generation": 6}, 409},
		{"stop", map[string]any{"generation": 6}, 409},
		{"rotate", map[string]any{"generation": 7, "command": "extra"}, 422},
		{"rotate", map[string]any{"generation": 7}, 200},
		{"stop", map[string]any{"generation": 7}, 200},
	} {
		w := call(h, "POST", "/vpn/workers/worker-nonce-1/"+row.path, row.body)
		if w.Code != row.want {
			t.Fatalf("%s: %d %s", row.path, w.Code, w.Body.String())
		}
	}
	if g.actions != 2 {
		t.Fatal("invalid control reached worker")
	}
	if w := call(h, "POST", "/vpn/workers/worker-old-1/stop", map[string]any{"generation": 7}); w.Code != 409 {
		t.Fatal("stale ID accepted")
	}
}

func TestExplicitServerPolicyRequiresAvailableCatalogCandidate(t *testing.T) {
	root := t.TempDir()
	pool := vpngate.Pool{UpdatedAt: time.Now(), Records: []vpngate.Record{{Server: vpngate.Server{ID: "relay", IP: "8.8.8.8"}}}}
	if err := pool.Save(filepath.Join(root, "pool.json")); err != nil {
		t.Fatal(err)
	}
	g := &managementStub{store: catalog.New(root)}
	h := New(g, nil)
	if _, err := h.policy(selection.Policy{Mode: "server", ServerID: "relay"}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.policy(selection.Policy{Mode: "server", ServerID: "unknown"}); err == nil {
		t.Fatal("unknown explicit server accepted")
	}
	if _, err := g.store.SetProvider("vpngate", false); err != nil {
		t.Fatal(err)
	}
	if _, err := h.policy(selection.Policy{Mode: "server", ServerID: "relay"}); err == nil {
		t.Fatal("disabled provider accepted for new selection")
	}
}

package gateway

import (
	"bindnet/vpn-egress/internal/selection"
	"context"
	"testing"
	"time"
)

func TestWorkerManagementRejectsStaleIDsAndOnlyStopsSelectedWorker(t *testing.T) {
	log := &factoryLog{}
	p := testPool(t, 2, log)
	other := selection.Policy{Mode: "countries", Countries: []string{"CA"}}
	a := request(t, p, selection.Policy{})
	defer a.Body.Close()
	b := request(t, p, other)
	defer b.Body.Close()
	rows := p.Status()["workers"].([]map[string]any)
	id := rows[0]["id"].(string)
	gen := rows[0]["generation"].(uint64)
	if p.ManageWorker(id, "rotate", gen+99) || p.ManageWorker("worker-old-1", "stop", gen) {
		t.Fatal("stale action accepted")
	}
	if !p.ManageWorker(id, "rotate", gen) || log.workers()[1].rotated.Load() != 0 {
		t.Fatal("rotation affected a different worker")
	}
	if !p.ManageWorker(id, "stop", gen) {
		t.Fatal("stop rejected")
	}
	select {
	case <-log.workers()[0].stopped:
	case <-time.After(time.Second):
		t.Fatal("selected worker did not stop")
	}
	select {
	case <-log.workers()[1].stopped:
		t.Fatal("other worker stopped")
	default:
	}
	if p.ManageWorker(id, "stop", gen) {
		t.Fatal("stopped incarnation accepted another action")
	}
	next := request(t, p, selection.Policy{})
	defer next.Body.Close()
	if p.ManageWorker(id, "stop", 0) {
		t.Fatal("old ID reached slot replacement")
	}
}

func TestWorkerIDsRemainDistinctAcrossPoolRestarts(t *testing.T) {
	one := testPool(t, 1, &factoryLog{})
	two := testPool(t, 1, &factoryLog{})
	for _, pool := range []*Pool{one, two} {
		res := request(t, pool, selection.Policy{})
		res.Body.Close()
	}
	first := one.Status()["workers"].([]map[string]any)[0]["id"]
	second := two.Status()["workers"].([]map[string]any)[0]["id"]
	if first == second {
		t.Fatal("restart reused worker control identity")
	}
}

func TestProviderSettingsPersistWithoutInterruptingActiveWorkers(t *testing.T) {
	log := &factoryLog{}
	p := testPool(t, 1, log)
	res := request(t, p, selection.Policy{})
	defer res.Body.Close()
	if _, err := p.SetProvider("vpngate", false); err != nil {
		t.Fatal(err)
	}
	if _, err := p.SetProvider("vpnbook", false); err != nil {
		t.Fatal(err)
	}
	if err := p.RefreshProviders(context.Background()); err != nil {
		t.Fatal(err)
	}
	view, err := p.Overview()
	if err != nil || view["countries"] == nil {
		t.Fatalf("overview compatibility: %v", err)
	}
	select {
	case <-log.workers()[0].stopped:
		t.Fatal("provider toggle interrupted active VPN")
	default:
	}
	if p.ServerExists("unknown") {
		t.Fatal("unknown relay accepted")
	}
}

func TestPoolStartsNoTunnelUntilAskedFor(t *testing.T) {
	log := &factoryLog{}
	p := testPool(t, 2, log)
	if len(log.workers()) != 0 || len(p.Status()["workers"].([]map[string]any)) != 0 {
		t.Fatal("o pool nao deve ligar tuneis sozinho")
	}
}

package slots

import (
	"bindnet/vpn-egress/internal/gateway/slots/slotstest"
	"bindnet/vpn-egress/internal/selection"
	"testing"
	"time"
)

func TestWorkerManagementRejectsStaleIDsAndOnlyStopsSelectedWorker(t *testing.T) {
	log := &slotstest.Fleet{}
	p := testPool(t, 2, log)
	other := selection.Policy{Mode: "countries", Countries: []string{"CA"}}
	a := slotstest.Request(t, p, selection.Policy{})
	defer a.Body.Close()
	b := slotstest.Request(t, p, other)
	defer b.Body.Close()
	rows := p.Status()["workers"].([]map[string]any)
	id := rows[0]["id"].(string)
	gen := rows[0]["generation"].(uint64)
	if p.ManageWorker(id, "rotate", gen+99) || p.ManageWorker("worker-old-1", "stop", gen) {
		t.Fatal("stale action accepted")
	}
	if !p.ManageWorker(id, "rotate", gen) || log.Workers()[1].Rotated.Load() != 0 {
		t.Fatal("rotation affected a different worker")
	}
	if !p.ManageWorker(id, "stop", gen) {
		t.Fatal("stop rejected")
	}
	select {
	case <-log.Workers()[0].Stopped:
	case <-time.After(time.Second):
		t.Fatal("selected worker did not stop")
	}
	select {
	case <-log.Workers()[1].Stopped:
		t.Fatal("other worker stopped")
	default:
	}
	if p.ManageWorker(id, "stop", gen) {
		t.Fatal("stopped incarnation accepted another action")
	}
	next := slotstest.Request(t, p, selection.Policy{})
	defer next.Body.Close()
	if p.ManageWorker(id, "stop", 0) {
		t.Fatal("old ID reached slot replacement")
	}
}

func TestWorkerIDsRemainDistinctAcrossPoolRestarts(t *testing.T) {
	one := testPool(t, 1, &slotstest.Fleet{})
	two := testPool(t, 1, &slotstest.Fleet{})
	for _, pool := range []*Pool{one, two} {
		res := slotstest.Request(t, pool, selection.Policy{})
		res.Body.Close()
	}
	first := one.Status()["workers"].([]map[string]any)[0]["id"]
	second := two.Status()["workers"].([]map[string]any)[0]["id"]
	if first == second {
		t.Fatal("restart reused worker control identity")
	}
}

func TestPoolStartsNoTunnelUntilAskedFor(t *testing.T) {
	log := &slotstest.Fleet{}
	p := testPool(t, 2, log)
	if len(log.Workers()) != 0 || len(p.Status()["workers"].([]map[string]any)) != 0 {
		t.Fatal("o pool nao deve ligar tuneis sozinho")
	}
}

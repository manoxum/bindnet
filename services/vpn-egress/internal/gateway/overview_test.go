package gateway

import (
	"bindnet/vpn-egress/internal/catalog"
	"bindnet/vpn-egress/internal/selection"
	"context"
	"testing"
)

type inventoryWorker struct {
	worker
	device string
}

func (w inventoryWorker) Status() map[string]any {
	status := w.worker.Status()
	status["servers"] = []map[string]any{{"id": "candidate-" + w.device, "provider": "vpngate", "country": "JP", "ip": "8.8.8.8", "healthy": true}}
	return status
}
func TestOverviewAggregatesAllWorkersWithoutDuplicatingCandidateInventories(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	log := &factoryLog{}
	p := newPool(ctx, t.TempDir(), 2, func(path, root, device string, mark uint32, policy selection.Policy) worker {
		return inventoryWorker{log.create(path, root, device, mark, policy), device}
	})
	a := request(t, p, selection.Policy{})
	defer a.Body.Close()
	b := request(t, p, selection.Policy{Mode: "countries", Countries: []string{"JP"}})
	defer b.Body.Close()
	view, err := p.Overview()
	if err != nil {
		t.Fatal(err)
	}
	if len(view["servers"].([]catalog.Server)) != 2 {
		t.Fatal("another worker's candidates were lost")
	}
	status := view["status"].(map[string]any)
	for _, w := range status["workers"].([]map[string]any) {
		if _, exists := w["servers"]; exists {
			t.Fatal("worker duplicated candidate inventory")
		}
	}
}

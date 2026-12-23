package gateway

import (
	"bindnet/vpn-egress/internal/selection"
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// verdictWorker responde ao teste como um tunel: os servidores «good-» ficam
// verificados e os «bad-» falham depois de started.
type verdictWorker struct {
	worker
	policy  selection.Policy
	pool    func() *Pool
	gauge   *atomic.Int32
	peak    *atomic.Int32
	stopped *atomic.Int32
}

func (w verdictWorker) Run(ctx context.Context) {
	w.gauge.Add(1)
	<-ctx.Done()
	w.gauge.Add(-1)
	w.stopped.Add(1)
}

func (w verdictWorker) Status() map[string]any {
	status := w.worker.Status()
	// concorrência lógica: testes em curso segundo a fila (o fim de um worker é assíncrono)
	q := &w.pool().tests
	q.mu.Lock()
	running := int32(len(q.running))
	q.mu.Unlock()
	for {
		peak := w.peak.Load()
		if running <= peak || w.peak.CompareAndSwap(peak, running) {
			break
		}
	}
	id := w.policy.ServerID
	if strings.HasPrefix(id, "good-") {
		status["currentServerId"] = id
		return status
	}
	status["ready"] = false
	status["servers"] = []map[string]any{{"id": id, "healthy": false, "checkedAt": time.Now().Add(time.Second), "error": "OpenVPN exited before probe"}}
	return status
}

func (w verdictWorker) RetryCandidate(string) bool { return true }

func seedCatalog(t *testing.T, root string, ids ...string) {
	t.Helper()
	pool := vpngate.Pool{}
	for _, id := range ids {
		pool.Records = append(pool.Records, vpngate.Record{Server: vpngate.Server{ID: id, IP: "8.8.8.8", Country: "JP", Provider: "vpngate"}})
	}
	if err := pool.Save(filepath.Join(root, "pool.json")); err != nil {
		t.Fatal(err)
	}
}

func testerPool(t *testing.T, limit int, ids ...string) (*Pool, *atomic.Int32, *atomic.Int32, *atomic.Int32) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	root := t.TempDir()
	seedCatalog(t, root, ids...)
	log := &factoryLog{}
	gauge, peak, stopped := &atomic.Int32{}, &atomic.Int32{}, &atomic.Int32{}
	var p *Pool
	p = newPool(ctx, root, limit, func(path, root, device string, mark uint32, policy selection.Policy) worker {
		return verdictWorker{log.create(path, root, device, mark, policy), policy, func() *Pool { return p }, gauge, peak, stopped}
	})
	return p, gauge, peak, stopped
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatal("tempo esgotado: " + what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestTestsRecordEachVerdictByServerIDAndStopTheirWorkers(t *testing.T) {
	p, gauge, _, stopped := testerPool(t, 4, "good-1", "bad-1")
	if added := p.QueueTests([]string{"good-1", "bad-1", "good-1"}); added != 2 {
		t.Fatalf("a fila aceitou %d IDs, esperava 2 (sem repetidos)", added)
	}
	waitFor(t, "lote concluído", func() bool { progress := p.TestProgress(); return !progress.Running && progress.Done == 2 })
	rows := map[string]vpngate.Record{}
	for _, r := range vpngate.Load(filepath.Join(p.root, "pool.json")).Records {
		rows[r.Server.ID] = r
	}
	if good := rows["good-1"]; !good.Healthy || good.CheckedAt.IsZero() || good.Failures != 0 {
		t.Fatalf("good-1 = %+v", good)
	}
	if bad := rows["bad-1"]; bad.Healthy || bad.Failures != 1 || bad.Error != "OpenVPN exited before probe" {
		t.Fatalf("bad-1 = %+v", bad)
	}
	waitFor(t, "workers de teste parados", func() bool { return gauge.Load() == 0 && stopped.Load() == 2 })
	waitFor(t, "slots libertados", func() bool {
		p.mu.Lock()
		defer p.mu.Unlock()
		for _, e := range p.slots {
			if e != nil {
				return false
			}
		}
		return true
	})
}

func TestTestsRunAtMostTwoAtATime(t *testing.T) {
	ids := []string{"good-1", "good-2", "good-3", "good-4", "good-5", "good-6"}
	p, _, peak, _ := testerPool(t, 8, ids...)
	p.QueueTests(ids)
	waitFor(t, "lote concluído", func() bool { return p.TestProgress().Done == len(ids) })
	if peak.Load() > testParallel {
		t.Fatalf("%d testes em simultâneo, o limite é %d", peak.Load(), testParallel)
	}
}

func TestTestsNeverTakeTheLastSlotFromAClient(t *testing.T) {
	p, _, _, _ := testerPool(t, 2, "good-1")
	if !p.spareSlot() {
		t.Fatal("sem clientes, um teste pode usar um slot")
	}
	hold, err := p.Hold(context.Background(), selection.Policy{Mode: "automatic"})
	if err != nil {
		t.Fatal(err)
	}
	defer hold.Release()
	if p.spareSlot() {
		t.Fatal("com um cliente ligado e um só slot livre, o teste deve esperar")
	}
}

func TestRetryQueuesATestForKnownServersOnly(t *testing.T) {
	p, _, _, _ := testerPool(t, 4, "good-1")
	if found, err := p.RetryServer("nope"); err != nil || found {
		t.Fatalf("servidor desconhecido: found=%v err=%v", found, err)
	}
	if found, err := p.RetryServer("good-1"); err != nil || !found {
		t.Fatalf("found=%v err=%v", found, err)
	}
	waitFor(t, "teste do Repetir", func() bool { progress := p.TestProgress(); return progress.Done == 1 && !progress.Running })
}

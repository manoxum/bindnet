package checks

import (
	"bindnet/vpn-egress/internal/catalog"
	"bindnet/vpn-egress/internal/gateway/slots"
	"bindnet/vpn-egress/internal/gateway/slots/slotstest"
	"bindnet/vpn-egress/internal/profiles"
	"bindnet/vpn-egress/internal/selection"
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"path/filepath"
	"sync/atomic"
	"testing"
)

type fixture struct {
	*Queue
	pool                 *slots.Pool
	root                 string
	gauge, peak, stopped *atomic.Int32
}

func newFixture(t *testing.T, limit int, ids ...string) *fixture {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	f := &fixture{root: t.TempDir(), gauge: &atomic.Int32{}, peak: &atomic.Int32{}, stopped: &atomic.Int32{}}
	slotstest.SeedCatalog(t, f.root, ids...)
	log := &slotstest.Fleet{}
	testing := func() int {
		f.mu.Lock()
		defer f.mu.Unlock()
		return len(f.running)
	}
	f.pool = slots.New(ctx, f.root, limit, func(path, root, device string, mark uint32, policy selection.Policy) slots.Worker {
		return slotstest.VerdictWorker{FakeWorker: log.Create(path, root, device, mark, policy), Policy: policy,
			Testing: testing, Gauge: f.gauge, Peak: f.peak, Stopped: f.stopped}
	})
	f.Queue = New(ctx, f.pool, profiles.New(filepath.Join(f.root, "uploads")), catalog.New(f.root))
	return f
}

func TestTestsRecordEachVerdictByServerIDAndStopTheirWorkers(t *testing.T) {
	p := newFixture(t, 4, "good-1", "bad-1")
	if added := p.Add([]string{"good-1", "bad-1", "good-1"}); added != 2 {
		t.Fatalf("a fila aceitou %d IDs, esperava 2 (sem repetidos)", added)
	}
	slotstest.WaitFor(t, "lote concluído", func() bool { progress := p.Progress(); return !progress.Running && progress.Done == 2 })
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
	slotstest.WaitFor(t, "workers de teste parados", func() bool { return p.gauge.Load() == 0 && p.stopped.Load() == 2 })
	slotstest.WaitFor(t, "slots libertados", func() bool {
		return p.pool.Status()["activeWorkers"] == 0
	})
}

func TestTestsRunAtMostTwoAtATime(t *testing.T) {
	ids := []string{"good-1", "good-2", "good-3", "good-4", "good-5", "good-6"}
	p := newFixture(t, 8, ids...)
	p.Add(ids)
	slotstest.WaitFor(t, "lote concluído", func() bool { return p.Progress().Done == len(ids) })
	if p.peak.Load() > testParallel {
		t.Fatalf("%d testes em simultâneo, o limite é %d", p.peak.Load(), testParallel)
	}
}

func TestTestsNeverTakeTheLastSlotFromAClient(t *testing.T) {
	p := newFixture(t, 2, "good-1")
	if !p.pool.Spare() {
		t.Fatal("sem clientes, um teste pode usar um slot")
	}
	hold, err := p.pool.Hold(context.Background(), selection.Policy{Mode: "automatic"})
	if err != nil {
		t.Fatal(err)
	}
	defer hold.Release()
	if p.pool.Spare() {
		t.Fatal("com um cliente ligado e um só slot livre, o teste deve esperar")
	}
}

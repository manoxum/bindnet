package gateway

import (
	"bindnet/vpn-egress/internal/gateway/slots"
	"bindnet/vpn-egress/internal/gateway/slots/slotstest"
	"bindnet/vpn-egress/internal/selection"
	"context"
	"sync/atomic"
	"testing"
)

func TestProviderSettingsPersistWithoutInterruptingActiveWorkers(t *testing.T) {
	log := &slotstest.Fleet{}
	p := testPool(t, 1, log)
	res := slotstest.Request(t, p, selection.Policy{})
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
	case <-log.Workers()[0].Stopped:
		t.Fatal("provider toggle interrupted active VPN")
	default:
	}
	if p.ServerExists("unknown") {
		t.Fatal("unknown relay accepted")
	}
}

func testPool(t *testing.T, limit int, f *slotstest.Fleet) *Pool {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return newPool(ctx, t.TempDir(), limit, func(path, root, device string, mark uint32, policy selection.Policy) slots.Worker {
		return f.Create(path, root, device, mark, policy)
	})
}

func TestRetryQueuesATestForKnownServersOnly(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	root := t.TempDir()
	slotstest.SeedCatalog(t, root, "good-1")
	log := &slotstest.Fleet{}
	gauge, peak, stopped := &atomic.Int32{}, &atomic.Int32{}, &atomic.Int32{}
	p := newPool(ctx, root, 4, func(path, root, device string, mark uint32, policy selection.Policy) slots.Worker {
		return slotstest.VerdictWorker{FakeWorker: log.Create(path, root, device, mark, policy), Policy: policy,
			Testing: func() int { return 0 }, Gauge: gauge, Peak: peak, Stopped: stopped}
	})
	if found, err := p.RetryServer("nope"); err != nil || found {
		t.Fatalf("servidor desconhecido: found=%v err=%v", found, err)
	}
	if found, err := p.RetryServer("good-1"); err != nil || !found {
		t.Fatalf("found=%v err=%v", found, err)
	}
	slotstest.WaitFor(t, "teste do Repetir", func() bool { progress := p.TestProgress(); return progress.Done == 1 && !progress.Running })
}

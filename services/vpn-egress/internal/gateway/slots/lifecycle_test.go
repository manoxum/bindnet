package slots

import (
	"bindnet/vpn-egress/internal/gateway/slots/slotstest"
	"bindnet/vpn-egress/internal/selection"
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestIdleEvictionWaitsForWorkerShutdownBeforeSlotReuse(t *testing.T) {
	stop := make(chan struct{})
	log := &slotstest.Fleet{Stop: stop}
	p := testPool(t, 1, log)
	res := slotstest.Request(t, p, selection.Policy{})
	_ = res.Body.Close()
	_ = res.Body.Close()
	other := selection.Policy{Mode: "countries", Countries: []string{"CA"}}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://origin.example/resource", nil)
	_, err := p.ClientFor(other).Do(req)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("slot reused before shutdown: %v", err)
	}
	if len(log.Workers()) != 1 {
		t.Fatal("second process started on occupied device")
	}
	close(stop)
	next := slotstest.Request(t, p, other)
	defer next.Body.Close()
	if len(log.Workers()) != 2 || next.Header.Get("X-Worker") != "tun0" {
		t.Fatal("released slot was not reused")
	}
	old := log.Workers()[0]
	if p.RotateGeneration(selection.Policy{}, old.Gen, "stale") {
		t.Fatal("retired worker accepted feedback")
	}
}

func TestOpenCONNECTPreventsEvictionUntilClose(t *testing.T) {
	log := &slotstest.Fleet{}
	p := testPool(t, 1, log)
	conn, err := p.DialFor(context.Background(), selection.Policy{}, "origin.example:443")
	if err != nil {
		t.Fatal(err)
	}
	policy := selection.Policy{Mode: "countries", Countries: []string{"JP"}}
	_, err = p.ClientFor(policy).Get("https://origin.example/resource")
	if !errors.Is(err, ErrCapacity) {
		t.Fatalf("open CONNECT evicted: %v", err)
	}
	_ = conn.Close()
	_ = conn.Close()
	res := slotstest.Request(t, p, policy)
	defer res.Body.Close()
	if len(log.Workers()) != 2 {
		t.Fatal("closed CONNECT retained slot")
	}
}

func TestPoolCancellationPreventsNewConnectionsAndStopsWorkers(t *testing.T) {
	log := &slotstest.Fleet{}
	ctx, cancel := context.WithCancel(context.Background())
	p := New(ctx, t.TempDir(), 1, func(path, root, device string, mark uint32, policy selection.Policy) Worker {
		return log.Create(path, root, device, mark, policy)
	})
	res := slotstest.Request(t, p, selection.Policy{}) // so existe worker depois de um pedido
	res.Body.Close()
	cancel()
	_, err := p.DialFor(context.Background(), selection.Policy{}, "origin.example:443")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("closed pool: %v", err)
	}
	select {
	case <-log.Workers()[0].Stopped:
	case <-time.After(time.Second):
		t.Fatal("worker did not stop")
	}
}

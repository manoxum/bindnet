package gateway

import (
	"bindnet/vpn-egress/internal/selection"
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"testing"
	"time"
)

func TestDistinctPoliciesRunConcurrentlyOnSeparateSlots(t *testing.T) {
	proceed := make(chan struct{})
	log := &factoryLog{entered: make(chan string, 2), proceed: proceed}
	p := testPool(t, 2, log)
	policies := []selection.Policy{{Mode: "automatic"}, {Mode: "countries", Countries: []string{"ca"}}}
	results := make(chan error, 2)
	for _, policy := range policies {
		go func(policy selection.Policy) {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			req, _ := http.NewRequestWithContext(ctx, "GET", "https://origin.example/resource", nil)
			res, err := p.ClientFor(policy).Do(req)
			if err == nil {
				err = res.Body.Close()
			}
			results <- err
		}(policy)
	}
	for range policies {
		select {
		case <-log.entered:
		case <-time.After(time.Second):
			t.Fatal("one policy blocked the other")
		}
	}
	close(proceed)
	for range policies {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	workers := log.workers()
	if len(workers) != 2 {
		t.Fatalf("workers: %d", len(workers))
	}
	for i, w := range workers {
		if w.device != []string{"tun0", "tun1"}[i] || w.mark != 0x5745+uint32(i) {
			t.Fatalf("slot collision: %+v", w)
		}
		if w.path != filepath.Join(w.root, "workers", []string{"slot-0", "slot-1"}[i], "pool.json") {
			t.Fatal(w.path)
		}
	}
}

func TestEquivalentPoliciesReuseWorkerAndRotationIsExact(t *testing.T) {
	log := &factoryLog{}
	p := testPool(t, 2, log)
	auto := request(t, p, selection.Policy{}) // outra saida, para provar que a rotacao nao a atinge
	defer auto.Body.Close()
	a := request(t, p, selection.Policy{Mode: "countries", Countries: []string{"ca", "GB", "CA"}})
	b := request(t, p, selection.Policy{Mode: "countries", Countries: []string{"UK", "CA"}})
	defer a.Body.Close()
	defer b.Body.Close()
	if a.Header.Get("X-Worker") != b.Header.Get("X-Worker") || len(log.workers()) != 2 {
		t.Fatal("normalized policy did not reuse worker")
	}
	worker := log.workers()[1]
	if p.RotateGeneration(selection.Policy{Mode: "automatic"}, worker.gen, "blocked") {
		t.Fatal("cross-policy rotation")
	}
	policy := selection.Policy{Mode: "countries", Countries: []string{"CA", "GB"}}
	if p.RotateGeneration(policy, worker.gen+100, "blocked") {
		t.Fatal("stale rotation")
	}
	if !p.RotateGeneration(policy, worker.gen, "blocked") || worker.rotated.Load() != 1 {
		t.Fatal("matching rotation not dispatched")
	}
	if log.workers()[0].rotated.Load() != 0 {
		t.Fatal("unrelated exit rotated")
	}
	status := p.Status()
	if status["exitIP"] != "tun0" || status["maxWorkers"] != 2 || status["activeWorkers"] != 2 {
		t.Fatalf("status: %#v", status)
	}
}

func TestBusySlotsFailClosedForHTTPAndCONNECT(t *testing.T) {
	p := testPool(t, 1, &factoryLog{})
	res := request(t, p, selection.Policy{})
	defer res.Body.Close()
	other := selection.Policy{Mode: "profile", ProfileID: "upload-example"}
	_, err := p.ClientFor(other).Get("https://origin.example/resource")
	if !errors.Is(err, ErrCapacity) {
		t.Fatalf("HTTP capacity: %v", err)
	}
	_, err = p.DialFor(context.Background(), other, "origin.example:443")
	if !errors.Is(err, ErrCapacity) {
		t.Fatalf("CONNECT capacity: %v", err)
	}
	conn, err := p.DialFor(context.Background(), selection.Policy{}, "origin.example:443")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if p.Status()["activeWorkers"] != 1 {
		t.Fatal("unexpected worker allocation")
	}
}

func TestInvalidAndCanceledRequestsDoNotAllocateWorkers(t *testing.T) {
	log := &factoryLog{}
	p := testPool(t, 8, log)
	_, err := p.DialFor(context.Background(), selection.Policy{Mode: "direct"}, "origin.example:443")
	if err == nil {
		t.Fatal("direct policy accepted by VPN pool")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = p.DialFor(ctx, selection.Policy{Mode: "countries", Countries: []string{"CA"}}, "origin.example:443")
	if !errors.Is(err, context.Canceled) || len(log.workers()) != 0 {
		t.Fatalf("canceled allocation: %v", err)
	}
}

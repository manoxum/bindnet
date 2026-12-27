package slotstest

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

// VerdictWorker responde ao teste como um tunel: os servidores «good-» ficam
// verificados e os «bad-» falham depois de started.
type VerdictWorker struct {
	*FakeWorker
	Policy  selection.Policy
	Testing func() int // testes em curso
	Gauge   *atomic.Int32
	Peak    *atomic.Int32
	Stopped *atomic.Int32
}

func (w VerdictWorker) Run(ctx context.Context) {
	w.Gauge.Add(1)
	<-ctx.Done()
	w.Gauge.Add(-1)
	w.Stopped.Add(1)
}

func (w VerdictWorker) Status() map[string]any {
	status := w.FakeWorker.Status()
	// concorrência lógica: testes em curso segundo a fila (o fim de um worker é assíncrono)
	running := int32(w.Testing())
	for {
		peak := w.Peak.Load()
		if running <= peak || w.Peak.CompareAndSwap(peak, running) {
			break
		}
	}
	id := w.Policy.ServerID
	if strings.HasPrefix(id, "good-") {
		status["currentServerId"] = id
		return status
	}
	status["ready"] = false
	status["servers"] = []map[string]any{{"id": id, "healthy": false, "checkedAt": time.Now().Add(time.Second), "error": "OpenVPN exited before probe"}}
	return status
}

func (w VerdictWorker) RetryCandidate(string) bool { return true }

func SeedCatalog(t *testing.T, root string, ids ...string) {
	t.Helper()
	pool := vpngate.Pool{}
	for _, id := range ids {
		pool.Records = append(pool.Records, vpngate.Record{Server: vpngate.Server{ID: id, IP: "8.8.8.8", Country: "JP", Provider: "vpngate"}})
	}
	if err := pool.Save(filepath.Join(root, "pool.json")); err != nil {
		t.Fatal(err)
	}
}

func WaitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatal("tempo esgotado: " + what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

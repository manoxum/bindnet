package sampling

import (
	"testing"
	"time"
)

func TestUsageSamplingGateRestsOnlyWhileHotspotIsStopped(t *testing.T) {
	var gate usageSamplingGate
	start := time.Date(2026, 12, 11, 21, 0, 0, 0, time.UTC)
	if !gate.due(start) {
		t.Fatal("o primeiro tick tem de amostrar")
	}

	gate.observe(start, false)
	for elapsed := time.Second; elapsed < usageSamplingIdleRecheck; elapsed += time.Second {
		if gate.due(start.Add(elapsed)) {
			t.Fatalf("hotspot parado: tick aos %s nao devia perguntar ao worker", elapsed)
		}
	}
	recheck := start.Add(usageSamplingIdleRecheck)
	if !gate.due(recheck) {
		t.Fatal("passado o repouso a amostragem tem de voltar a perguntar")
	}

	gate.observe(recheck, true)
	if !gate.due(recheck.Add(time.Second)) {
		t.Fatal("com o hotspot no ar cada tick amostra")
	}
}

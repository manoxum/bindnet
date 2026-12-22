package hotspot

import "testing"

func TestDailyUsageAccumulator(t *testing.T) {
	acc := &dailyUsageAccumulator{pending: map[string]*usageDelta{}}
	acc.add("aa:bb", 100, 20)
	acc.add("aa:bb", 50, -5) // delta negativo (contador reiniciado) nao subtrai
	acc.add("cc:dd", 0, 0)   // nada a registar
	drained := acc.drain()
	if len(drained) != 1 || drained["aa:bb"].download != 150 || drained["aa:bb"].upload != 20 {
		t.Fatalf("acumulado inesperado: %+v", drained["aa:bb"])
	}
	if len(acc.drain()) != 0 {
		t.Fatal("drain deve esvaziar o acumulado")
	}
}

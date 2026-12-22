package dnsserver

import (
	"reflect"
	"testing"
	"time"
)

func TestHopOrderPutsFailedChannelsLast(t *testing.T) {
	health := &hopHealth{failedUntil: map[string]time.Time{}}
	now := time.Now()
	hops := []string{"10.234.2.140", "192.168.15.1", "10.0.0.9"}

	health.fail("10.234.2.140", now)
	if got, want := health.order(hops, now), []string{"192.168.15.1", "10.0.0.9", "10.234.2.140"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ordem = %v, esperava %v", got, want)
	}
	if got := health.order(hops, now.Add(hopPenalty+time.Second)); !reflect.DeepEqual(got, hops) {
		t.Fatalf("penalidade expirada devia restaurar a ordem, veio %v", got)
	}
	health.fail("10.234.2.140", now)
	health.ok("10.234.2.140")
	if got := health.order(hops, now); !reflect.DeepEqual(got, hops) {
		t.Fatalf("canal recuperado devia voltar ao lugar, veio %v", got)
	}
}

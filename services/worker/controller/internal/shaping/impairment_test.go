package shaping

import (
	"strings"
	"testing"
)

func TestImpairmentNetemArgs(t *testing.T) {
	imp := &impairment{DelayMs: 120, JitterMs: 30, LossPercent: 1.5, RateKbit: 1500}
	got := strings.Join(imp.netemArgs(), " ")
	want := "netem delay 120ms 30ms distribution normal loss 1.5% rate 1500kbit"
	if got != want {
		t.Fatalf("netem = %q, quer %q", got, want)
	}
	if !imp.active() || (&impairment{}).active() || (*impairment)(nil).active() {
		t.Fatal("active() incorreto")
	}
}

func TestImpairmentValidate(t *testing.T) {
	bad := []impairment{
		{DelayMs: -1}, {DelayMs: 6000}, {DelayMs: 10, JitterMs: 20}, {LossPercent: 101}, {RateKbit: -5},
	}
	for _, imp := range bad {
		imp := imp
		if err := imp.validate(); err == nil {
			t.Errorf("esperava erro para %+v", imp)
		}
	}
	ok := impairment{DelayMs: 300, JitterMs: 100, LossPercent: 0, RateKbit: 0}
	if err := ok.validate(); err != nil {
		t.Fatal(err)
	}
	if err := (*impairment)(nil).validate(); err != nil {
		t.Fatal(err)
	}
}

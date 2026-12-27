package pool

import (
	"bindnet/vpn-egress/internal/vpngate/relay"
	"testing"
	"time"
)

func TestUntestedRelaysAreNotStarvedByFailuresWhoseCooldownExpired(t *testing.T) {
	now := time.Now()
	p := Pool{UpdatedAt: now, Records: []Record{
		{CheckedAt: now.Add(-10 * time.Minute), RetryAt: now.Add(-time.Minute), Failures: 1},
		{}, {},
	}}
	if p.Next(now) != 1 {
		t.Fatal("retries exhausted server before exploring available pool")
	}
	p.Result(1, false, "unreachable", now)
	if p.Next(now) != 2 {
		t.Fatal("untested candidate did not receive next preflight")
	}
	p.Result(2, false, "unreachable", now)
	if p.Next(now.Add(6*time.Minute)) != 0 {
		t.Fatal("failed pool does not retry least recently checked relay")
	}
}

func TestKnownHealthyRelayIsPreferredForFreshReconnectionProbe(t *testing.T) {
	now := time.Now()
	p := Pool{UpdatedAt: now, Records: []Record{{}, {Healthy: true, CheckedAt: now.Add(-time.Minute)}}}
	if p.Next(now) != 1 {
		t.Fatal("previously working relay lost to unknown candidate")
	}
	p.Result(1, false, "reconnection failed", now)
	if p.Next(now) != 0 {
		t.Fatal("failed reconnection did not progress to fresh candidate")
	}
}

func TestFailedImportedRelayDoesNotStarveFreshPublicCandidates(t *testing.T) {
	now := time.Now()
	p := Pool{UpdatedAt: now, Records: []Record{
		{Server: relay.Server{Local: true}, CheckedAt: now.Add(-10 * time.Minute), RetryAt: now.Add(-time.Minute), Failures: 1},
		{},
	}}
	if p.Next(now) != 1 {
		t.Fatal("failed imported relay starved an untested public candidate")
	}
	p.Records[1].Healthy = true
	if p.Next(now) != 1 {
		t.Fatal("failed imported relay displaced a proven relay")
	}
}

package pool

import (
	"bindnet/vpn-egress/internal/vpngate/relay"
	"testing"
	"time"
)

func TestCandidateMustBeProbedAndBlockedExitEntersCooldown(t *testing.T) {
	now := time.Now().UTC()
	var p Pool
	p.Merge([]relay.Server{{ID: "first", IP: "8.8.8.8", Port: "443"}, {ID: "second", IP: "1.1.1.1", Port: "443"}}, now)
	if p.Next(now) != 0 || p.Records[0].Healthy || !p.Records[0].CheckedAt.IsZero() {
		t.Fatal("CSV discovery pretended to prove health")
	}
	p.Result(0, false, "blocked", now)
	if p.Next(now) != 1 || !p.Records[0].RetryAt.After(now) {
		t.Fatal("failed exit reused without cooldown")
	}
	p.Result(1, true, "", now)
	path := t.TempDir() + "/pool.json"
	if err := p.Save(path); err != nil {
		t.Fatal(err)
	}
	copy := Load(path)
	copy.Merge([]relay.Server{{ID: "first updated", IP: "8.8.8.8", Port: "443"}, {ID: "second", IP: "1.1.1.1", Port: "443"}}, now.Add(time.Hour))
	if copy.Records[0].Failures != 1 || copy.Records[0].Error != "blocked" || !copy.Records[1].Healthy {
		t.Fatal("refresh lost health history")
	}
	if copy.Next(now.Add(26*time.Hour)) != -1 {
		t.Fatal("expired official list remains eligible")
	}
}

func TestRestoredProviderCountryUsesISOCodeWithoutLosingIdentity(t *testing.T) {
	p := Pool{Records: []Record{{Server: relay.Server{ID: "legacy-uk", IP: "8.8.8.8", Port: "443", Country: "UK"}, Healthy: true}}}
	p.WithLocal(nil)
	if len(p.Records) != 1 || p.Records[0].Server.Country != "GB" || p.Records[0].Server.ID != "legacy-uk" || !p.Records[0].Healthy {
		t.Fatal("country normalization changed identity or lost health", p.Records)
	}
}

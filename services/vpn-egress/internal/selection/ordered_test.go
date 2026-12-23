package selection

import (
	"bindnet/vpn-egress/internal/vpngate"
	"testing"
	"time"
)

func orderedPool(now time.Time, records ...vpngate.Record) vpngate.Pool {
	return vpngate.Pool{UpdatedAt: now, Records: records}
}

func TestOrderedPolicyNormalizesAndKeepsPriorityOrder(t *testing.T) {
	p, err := Policy{Mode: "ordered", Sources: []Source{{"country", "jp"}, {"profile", "upload-x"}, {"country", "JP"}, {"country", "uk"}}, Providers: []string{"VPNGate"}}.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Sources) != 3 || p.Sources[0].Value != "JP" || p.Sources[2].Value != "GB" || p.Providers[0] != "vpngate" {
		t.Fatalf("%+v", p)
	}
	swapped, _ := Policy{Mode: "ordered", Sources: []Source{{"profile", "upload-x"}, {"country", "JP"}, {"country", "GB"}}, Providers: []string{"vpngate"}}.Normalize()
	if p.Key() == swapped.Key() {
		t.Fatal("a ordem tem de fazer parte da chave")
	}
	for _, bad := range []Policy{
		{Mode: "ordered"},
		{Mode: "ordered", Sources: []Source{{"country", "JPN"}}},
		{Mode: "ordered", Sources: []Source{{"country", "JP"}}, Providers: []string{"x"}},
		{Mode: "ordered", Sources: []Source{{"url", "http://a"}}},
		{Mode: "ordered", Sources: []Source{{"profile", "../a"}}},
		{Mode: "ordered", Sources: []Source{{"country", "JP"}}, Countries: []string{"JP"}},
	} {
		if _, err := bad.Normalize(); err == nil {
			t.Fatalf("devia recusar %+v", bad)
		}
	}
}

func TestOrderedPicksHighestPriorityAvailableTier(t *testing.T) {
	now := time.Now()
	jp := vpngate.Server{ID: "jp1", Country: "JP", Provider: "vpngate"}
	book := vpngate.Server{ID: "us1", Country: "US", Provider: "vpnbook"}
	gate := vpngate.Server{ID: "us2", Country: "US", Provider: "vpngate"}
	mine := vpngate.Server{ID: "upload-a", Country: "DE", Local: true}
	pool := orderedPool(now, vpngate.Record{Server: gate}, vpngate.Record{Server: book}, vpngate.Record{Server: mine}, vpngate.Record{Server: jp})
	policy, _ := Policy{Mode: "ordered", Sources: []Source{{"country", "JP"}, {"profile", "upload-a"}, {"country", "US"}}, Providers: []string{"vpnbook"}}.Normalize()
	c := NewFor(policy, func(string) {})
	// JP so existe no VPN Gate, que o filtro exclui: cai para o perfil proprio.
	if i := c.NextAllowed(pool, now, func(vpngate.Server) bool { return true }); pool.Records[i].Server.ID != "upload-a" {
		t.Fatalf("esperava o perfil proprio, veio %s", pool.Records[i].Server.ID)
	}
	// Sem o perfil (em quarentena), cai para US filtrado ao VPNBook.
	pool.Records[2].RetryAt = now.Add(time.Hour)
	if i := c.NextAllowed(pool, now, func(vpngate.Server) bool { return true }); pool.Records[i].Server.ID != "us1" {
		t.Fatalf("esperava us1, veio %d", i)
	}
	// Sem filtro de provedores o JP volta a ser a 1.a prioridade.
	open, _ := Policy{Mode: "ordered", Sources: []Source{{"country", "JP"}, {"country", "US"}}}.Normalize()
	if i := NewFor(open, func(string) {}).NextAllowed(pool, now, func(vpngate.Server) bool { return true }); pool.Records[i].Server.ID != "jp1" {
		t.Fatalf("esperava jp1, veio %d", i)
	}
	if open.Matches(mine) || !open.Matches(jp) {
		t.Fatal("Matches deve seguir as fontes")
	}
}

func TestOrderedPolicyRecognizesNewProvidersWithoutChangingPriority(t *testing.T) {
	policy, err := (Policy{Mode: "ordered", Sources: []Source{{Kind: "country", Value: "FR"}, {Kind: "country", Value: "NL"}}, Providers: []string{"riseup", "coopvpn"}}).Normalize()
	if err != nil {
		t.Fatal(err)
	}
	if policy.Tier(vpngate.Server{Provider: "riseup", Country: "FR"}) != 0 || policy.Tier(vpngate.Server{Provider: "coopvpn", Country: "NL"}) != 1 || policy.Tier(vpngate.Server{Provider: "vpnbook", Country: "FR"}) != -1 {
		t.Fatal("provider restriction or source priority changed")
	}
}

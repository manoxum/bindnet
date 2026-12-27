package mobile

import (
	"context"
	"testing"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/node"
)

func TestSearchPhonesKeepsOnePerPhone(t *testing.T) {
	s := &Phones{}
	if _, err := s.SearchPhones(context.Background()); err == nil {
		t.Fatal("sem worker devia falhar")
	}
	phone := "cccccccccccccccccccccccccccccccc"
	s.SetPhoneLocator(func(context.Context) ([]model.Found, error) {
		return []model.Found{{Address: "192.168.1.5:8532", Fingerprint: phone, NodeName: " Pixel "}, {Address: "10.0.0.5:8532", Fingerprint: phone}, {Address: "10.0.0.6:8532", Fingerprint: "x"}}, nil
	})
	found, err := s.SearchPhones(context.Background())
	if err != nil || len(found) != 1 || found[0].NodeName != "Pixel" || found[0].Address != "192.168.1.5:8532" {
		t.Fatalf("celulares = %+v, %v", found, err)
	}
}

func TestIssueToPhoneOnlyInLocalNetwork(t *testing.T) {
	for _, address := range []string{"", "8.8.8.8:8532", "backend:80", "127.0.0.1:8532", "192.168.1.5"} {
		if _, err := (&Phones{Node: &node.Node{}}).IssueToPhone(context.Background(), address, "", model.Terms{OfferAll: true}); err == nil {
			t.Fatalf("aceitou %q", address)
		}
	}
}

// Um celular com o Wi-Fi em poupanca falha voltas: a busca insiste, junta o que
// aparece e nao repete o mesmo celular.
func TestSearchPhonesInsists(t *testing.T) {
	a := model.Found{Address: "10.0.0.2:8532", Fingerprint: "aaaaaaaaaaaaaaaa", NodeName: "A"}
	b := model.Found{Address: "10.0.0.3:8532", Fingerprint: "bbbbbbbbbbbbbbbb", NodeName: "B"}
	cases := []struct {
		answers      [][]model.Found
		found, calls int
	}{
		{[][]model.Found{{}, {}, {a}}, 1, 3},
		{[][]model.Found{{a}, {a, b}}, 2, 2},
		{[][]model.Found{{}, {}, {}, {}, {}}, 0, phoneSearchRounds},
	}
	for _, c := range cases {
		calls := 0
		s := &Phones{}
		s.SetPhoneLocator(func(context.Context) ([]model.Found, error) { calls++; return c.answers[calls-1], nil })
		phones, err := s.SearchPhones(context.Background())
		if err != nil || len(phones) != c.found || calls != c.calls {
			t.Errorf("%v: %d celulares em %d voltas (%v), quero %d em %d", c.answers, len(phones), calls, err, c.found, c.calls)
		}
	}
}

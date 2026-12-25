package pairing

import (
	"context"
	"testing"
)

// Um celular com o Wi-Fi em poupanca falha voltas: a busca insiste, junta o que
// aparece e nao repete o mesmo celular.
func TestSearchPhonesInsists(t *testing.T) {
	a := Found{Address: "10.0.0.2:8532", Fingerprint: "aaaaaaaaaaaaaaaa", NodeName: "A"}
	b := Found{Address: "10.0.0.3:8532", Fingerprint: "bbbbbbbbbbbbbbbb", NodeName: "B"}
	cases := []struct {
		answers      [][]Found
		found, calls int
	}{
		{[][]Found{{}, {}, {a}}, 1, 3},
		{[][]Found{{a}, {a, b}}, 2, 2},
		{[][]Found{{}, {}, {}, {}, {}}, 0, phoneSearchRounds},
	}
	for _, c := range cases {
		calls := 0
		s := &Service{}
		s.SetPhoneLocator(func(context.Context) ([]Found, error) { calls++; return c.answers[calls-1], nil })
		phones, err := s.SearchPhones(context.Background())
		if err != nil || len(phones) != c.found || calls != c.calls {
			t.Errorf("%v: %d celulares em %d voltas (%v), quero %d em %d", c.answers, len(phones), calls, err, c.found, c.calls)
		}
	}
}

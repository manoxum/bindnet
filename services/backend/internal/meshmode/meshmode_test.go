package meshmode

import "testing"

func TestParseAndDirections(t *testing.T) {
	cases := []struct {
		value         string
		mode          Mode
		send, receive bool
	}{
		{"", Both, true, true},
		{"lixo", Both, true, true},
		{"both", Both, true, true},
		{"receive", Receive, false, true},
		{"send", Send, true, false},
		{"off", Off, false, false},
	}
	for _, c := range cases {
		m := Parse(c.value)
		if m != c.mode || m.CanSend() != c.send || m.CanReceive() != c.receive {
			t.Errorf("%q: modo %s, enviar %v, receber %v", c.value, m, m.CanSend(), m.CanReceive())
		}
	}
	if Valid("") || Valid("lixo") || !Valid("off") {
		t.Fatal("Valid devia aceitar so os quatro modos")
	}
}

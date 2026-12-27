package policies

import (
	"testing"
)

func TestPolicyNormalize(t *testing.T) {
	ok := []Policy{{}, {Mode: "direct", ProfileID: "x"}, {Mode: "automatic"}, {Mode: "profile", ProfileID: "up-1"},
		{Mode: "server", ServerID: "vpngate-1.2.3.4_udp"}, {Mode: "countries", Countries: []string{"jp", " kr "}}}
	for _, p := range ok {
		if _, err := p.Normalize(); err != nil {
			t.Errorf("%+v devia ser valida: %v", p, err)
		}
	}
	bad := []Policy{{Mode: "wireguard"}, {Mode: "profile"}, {Mode: "profile", ProfileID: "../etc"},
		{Mode: "server", ServerID: "a b"}, {Mode: "countries"}, {Mode: "countries", Countries: []string{"JPN"}}}
	for _, p := range bad {
		if _, err := p.Normalize(); err == nil {
			t.Errorf("%+v devia ser recusada", p)
		}
	}
	if p, _ := (Policy{Mode: "countries", Countries: []string{"jp"}}).Normalize(); p.Countries[0] != "JP" {
		t.Error("paises devem ficar em maiusculas")
	}
}

package vpn

import "testing"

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

func TestComputeStatesOverrideBeatsDefault(t *testing.T) {
	settings := Settings{Enabled: true, DefaultPolicy: Policy{Mode: "automatic"}, DNS: "1.1.1.1"}
	overrides := map[string]Policy{"aa:aa:aa:aa:aa:01": {Mode: "direct"}, "aa:aa:aa:aa:aa:02": {Mode: "countries", Countries: []string{"JP"}}}
	clients := []LiveClient{{"aa:aa:aa:aa:aa:01", "10.91.2.5"}, {"aa:aa:aa:aa:aa:02", "10.91.2.6"}, {"aa:aa:aa:aa:aa:03", "10.91.2.7"}}
	states, wanted := computeStates(settings, overrides, clients)
	if len(wanted) != 2 || wanted[0].IP != "10.91.2.6" || wanted[1].Policy.Mode != "automatic" {
		t.Fatalf("wanted: %+v", wanted)
	}
	if states[0].Source != "device" || states[0].Policy.UsesVPN() || states[2].Source != "default" {
		t.Fatalf("states: %+v", states)
	}
}

func TestComputeStatesDisabledSteersNobody(t *testing.T) {
	settings := Settings{Enabled: false, DefaultPolicy: Policy{Mode: "automatic"}}
	states, wanted := computeStates(settings, map[string]Policy{"m": {Mode: "automatic"}}, []LiveClient{{"m", "10.91.2.5"}})
	if len(wanted) != 0 || states[0].Source != "off" {
		t.Fatalf("VPN desligada nao encaminha: %+v %+v", states, wanted)
	}
}

func TestSettingsValidateRejectsPrivateDNS(t *testing.T) {
	for _, dns := range []string{"192.168.1.1", "127.0.0.1", "x", ""} {
		if _, err := (Settings{DefaultPolicy: Policy{Mode: "direct"}, DNS: dns}).validate(); err == nil {
			t.Errorf("dns %q devia ser recusado", dns)
		}
	}
}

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
	states, wanted := computeStates(settings, overrides, nil, clients)
	if len(wanted) != 2 || wanted[0].IP != "10.91.2.6" || wanted[1].Policy.Mode != "automatic" {
		t.Fatalf("wanted: %+v", wanted)
	}
	if states[0].Source != "device" || states[0].Policy.UsesVPN() || states[2].Source != "default" {
		t.Fatalf("states: %+v", states)
	}
}

func TestComputeStatesDisabledSteersNobody(t *testing.T) {
	settings := Settings{Enabled: false, DefaultPolicy: Policy{Mode: "automatic"}}
	states, wanted := computeStates(settings, map[string]Policy{"m": {Mode: "automatic"}}, nil, []LiveClient{{"m", "10.91.2.5"}})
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

func TestDynamicProfileValidateAndResolve(t *testing.T) {
	d, err := DynamicProfile{Name: " Trabalho ", Sources: []Source{{"country", "jp"}, {"profile", "upload-a"}, {"country", "JP"}}, Providers: []string{"VPNBook"}}.validate()
	if err != nil || d.Name != "Trabalho" || len(d.Sources) != 2 || d.Sources[0].Value != "JP" || d.Providers[0] != "vpnbook" {
		t.Fatalf("%+v %v", d, err)
	}
	if p := d.Resolve(); p.Mode != "ordered" || len(p.Sources) != 2 || p.Providers[0] != "vpnbook" {
		t.Fatalf("%+v", p)
	}
	for _, bad := range []DynamicProfile{{}, {Name: "x"}, {Name: "x", Sources: []Source{{"url", "a"}}},
		{Name: "x", Sources: []Source{{"country", "JPN"}}}, {Name: "x", Sources: []Source{{"profile", "../a"}}},
		{Name: "x", Sources: []Source{{"country", "JP"}}, Providers: []string{"tor"}}} {
		if _, err := bad.validate(); err == nil {
			t.Errorf("devia recusar %+v", bad)
		}
	}
	if _, err := (Policy{Mode: "dynamic", DynamicID: "dyn-0123456789ab"}).Normalize(); err != nil {
		t.Error(err)
	}
	if _, err := (Policy{Mode: "dynamic", DynamicID: "x"}).Normalize(); err == nil {
		t.Error("id invalido devia ser recusado")
	}
}

func TestComputeStatesResolvesDynamicAndBlocksMissing(t *testing.T) {
	settings := Settings{Enabled: true, DefaultPolicy: Policy{Mode: "direct"}, DNS: "1.1.1.1"}
	dyn := map[string]DynamicProfile{"dyn-0123456789ab": {ID: "dyn-0123456789ab", Sources: []Source{{"country", "JP"}}}}
	overrides := map[string]Policy{
		"aa:aa:aa:aa:aa:01": {Mode: "dynamic", DynamicID: "dyn-0123456789ab"},
		"aa:aa:aa:aa:aa:02": {Mode: "dynamic", DynamicID: "dyn-ffffffffffff"},
	}
	states, wanted := computeStates(settings, overrides, dyn, []LiveClient{{"aa:aa:aa:aa:aa:01", "10.91.2.5"}, {"aa:aa:aa:aa:aa:02", "10.91.2.6"}})
	if len(wanted) != 1 || wanted[0].Policy.Mode != "ordered" || wanted[0].IP != "10.91.2.5" {
		t.Fatalf("%+v", wanted)
	}
	if states[1].Error == "" || states[1].Slot != -1 {
		t.Fatalf("perfil removido devia ficar bloqueado: %+v", states[1])
	}
}

func TestDynamicProfilesAcceptNewProviderIDs(t *testing.T) {
	for _, id := range []string{"riseup", "coopvpn"} {
		profile, err := (DynamicProfile{Name: "VPN comunitária", Sources: []Source{{Kind: "country", Value: "FR"}}, Providers: []string{id}}).validate()
		if err != nil || len(profile.Resolve().Providers) != 1 || profile.Resolve().Providers[0] != id {
			t.Fatalf("provedor %s recusado: %v", id, err)
		}
	}
}

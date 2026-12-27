package policies

import (
	"testing"
)

func TestDynamicProfileValidateAndResolve(t *testing.T) {
	d, err := DynamicProfile{Name: " Trabalho ", Sources: []Source{{"country", "jp"}, {"profile", "upload-a"}, {"country", "JP"}}, Providers: []string{"VPNBook"}}.Validate()
	if err != nil || d.Name != "Trabalho" || len(d.Sources) != 2 || d.Sources[0].Value != "JP" || d.Providers[0] != "vpnbook" {
		t.Fatalf("%+v %v", d, err)
	}
	if p := d.Resolve(); p.Mode != "ordered" || len(p.Sources) != 2 || p.Providers[0] != "vpnbook" {
		t.Fatalf("%+v", p)
	}
	for _, bad := range []DynamicProfile{{}, {Name: "x"}, {Name: "x", Sources: []Source{{"url", "a"}}},
		{Name: "x", Sources: []Source{{"country", "JPN"}}}, {Name: "x", Sources: []Source{{"profile", "../a"}}},
		{Name: "x", Sources: []Source{{"country", "JP"}}, Providers: []string{"tor"}}} {
		if _, err := bad.Validate(); err == nil {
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

func TestDynamicProfilesAcceptNewProviderIDs(t *testing.T) {
	for _, id := range []string{"riseup", "coopvpn"} {
		profile, err := (DynamicProfile{Name: "VPN comunitária", Sources: []Source{{Kind: "country", Value: "FR"}}, Providers: []string{id}}).Validate()
		if err != nil || len(profile.Resolve().Providers) != 1 || profile.Resolve().Providers[0] != id {
			t.Fatalf("provedor %s recusado: %v", id, err)
		}
	}
}

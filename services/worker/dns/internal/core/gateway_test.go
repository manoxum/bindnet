package core

import "testing"

func TestNormalizeGateway(t *testing.T) {
	cases := map[string]string{
		"https://Bindnet.Example.com/":     "https://bindnet.example.com",
		"https://bindnet.example.com:443":  "https://bindnet.example.com",
		"https://bindnet.example.com:8443": "https://bindnet.example.com:8443",
		"http://bindnet.example.com":       "",
		"https://10.0.0.1":                 "",
		"https://user@bindnet.example.com": "",
		"https://bindnet.example.com/x":    "",
		"https://bindnet.example.com/?a=1": "",
		"https://localhost":                "",
		"https://bad_host.example.com":     "",
		"bindnet.example.com":              "",
	}
	for raw, want := range cases {
		got, ok := NormalizeGateway(raw)
		if got != want || ok != (want != "") {
			t.Errorf("NormalizeGateway(%q) = %q, %v; want %q", raw, got, ok, want)
		}
	}
}

func TestAcceptGatewayRejectsMeshAndLocalNames(t *testing.T) {
	cfg := &Config{
		TLDs:        map[string]bool{"local.com": true},
		DomainZones: map[string]bool{"xcosta.bnet.com": true},
	}
	for _, raw := range []string{
		"https://gw.xcosta.bnet.com",
		"https://flowcore.ahmed.bnet.com", // dentro da raiz da malha (bnet.com)
		"https://bnet.com",
		"https://admin.bindnet.local.com",
	} {
		if got := cfg.AcceptGateway(raw); got != "" {
			t.Errorf("AcceptGateway(%q) = %q; want rejected", raw, got)
		}
	}
	if got := cfg.AcceptGateway("https://ahmed.pangolin.example.org"); got != "https://ahmed.pangolin.example.org" {
		t.Errorf("public gateway rejected: %q", got)
	}
}

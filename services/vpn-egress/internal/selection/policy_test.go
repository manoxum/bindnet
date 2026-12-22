package selection

import (
	"bindnet/vpn-egress/internal/vpngate"
	"testing"
)

func TestSpecificServerKeepsAnExactStableIdentity(t *testing.T) {
	p := Policy{Mode: "server", ServerID: "vpnbook-ca1.vpnbook.com-tcp443"}
	normalized, err := p.Normalize()
	if err != nil || !normalized.Matches(vpngate.Server{ID: p.ServerID}) || normalized.Matches(vpngate.Server{ID: p.ServerID + "-other"}) {
		t.Fatal("specific server did not match exact published identity", err)
	}
	if p.Key() == (Policy{Mode: "profile", ProfileID: p.ServerID}).Key() {
		t.Fatal("server and private profile policies collided")
	}
	for _, policy := range []Policy{
		{Mode: "server"}, {Mode: "server", ServerID: "../relay"}, {Mode: "server", ServerID: "host:443"},
		{Mode: "server", ServerID: "relay", Countries: []string{"US"}}, {Mode: "automatic", ServerID: "relay"},
		{Mode: "profile", ProfileID: "upload-valid", ServerID: "relay"}, {Mode: "countries", Countries: []string{"US"}, ServerID: "relay"},
	} {
		if _, err := policy.Normalize(); err == nil {
			t.Fatal("ambiguous or unsafe server policy accepted", policy)
		}
	}
}

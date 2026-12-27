package tunnels

import (
	"strings"
	"testing"

	"bindnet/backend/internal/meshtunnel/zones"
)

func TestDesiredTunnelsOnePerRemoteZone(t *testing.T) {
	routes := []RemoteRoute{
		{Domain: "xcosta.bnet.com", Owner: "Daniel", NextHop: "", Source: "self", State: "ok"},
		{Domain: "ahmed.bnet.com", Owner: "Ahmed", NextHop: "10.234.2.140", NextHops: []string{"192.168.15.1:8531", "10.234.2.140", "10.234.2.140"}, Source: "10.234.2.140:8531", State: "ok"},
		{Domain: "flowcore.ahmed.bnet.com", Owner: "Ahmed", NextHop: "10.234.2.140", Source: "10.234.2.140:8531", State: "ok"},
		{Domain: "velho.bnet.com", Owner: "Velho", NextHop: "10.0.0.9", Source: "10.0.0.9:8531", State: "stale"},
		{Domain: "mau.bnet.com", Owner: "Mau", NextHop: "evil;include /etc/passwd", Source: "x", State: "ok"},
		{Domain: "app.xcosta.bnet.com", Owner: "Outro", NextHop: "10.0.0.5", Source: "10.0.0.5:8531", State: "ok"},
	}
	got := Desired(routes, zones.New([]string{"xcosta.bnet.com"}, nil))
	if len(got) != 1 {
		t.Fatalf("esperava so o tunel de ahmed.bnet.com, veio %+v", got)
	}
	tunnel := got[0]
	if tunnel.Domain != "ahmed.bnet.com" || strings.Join(tunnel.Hops, ",") != "10.234.2.140,192.168.15.1" {
		t.Fatalf("tunel inesperado: %+v", tunnel)
	}
	// A exposicao de zona do outro no (flowcore.ahmed.bnet.com) entra no
	// certificado da zona: app.flowcore.ahmed.bnet.com tem de ser coberto.
	want := "ahmed.bnet.com,*.ahmed.bnet.com,flowcore.ahmed.bnet.com,*.flowcore.ahmed.bnet.com"
	if got := strings.Join(CertificateDomains(tunnel), ","); got != want {
		t.Fatalf("certificateDomains = %s, want %s", got, want)
	}
}

func TestHostileRoutesNeverGetATunnel(t *testing.T) {
	route := func(domain string) RemoteRoute {
		return RemoteRoute{Domain: domain, Owner: "Mau", NextHop: "10.0.0.66", Source: "10.0.0.66:8531", State: "ok"}
	}
	routes := []RemoteRoute{
		route("google.com"), route("www.google.com"), route("bnet.com"), route("com"),
		route("local.com"), route("admin.drcae.local.com"), route("xcosta.bnet.com"),
		route("app.xcosta.bnet.com"), route("flowcore.local.com"), route("nginx.bnet.com"),
	}
	allowed := zones.New([]string{"xcosta.bnet.com"}, []string{"local.com", "nginx.bnet.com"})
	if got := Desired(routes, allowed); len(got) != 0 {
		t.Fatalf("rotas fora da malha ou de nomes locais ganharam tunel: %+v", got)
	}
	// Pai de um so rotulo (costa.bnet -> bnet) so conta se declarado.
	if got := Desired([]RemoteRoute{route("ahmed.bnet")}, zones.New([]string{"costa.bnet"}, nil)); len(got) != 0 {
		t.Fatalf("raiz de um rotulo nao declarada aceite: %+v", got)
	}
	if got := Desired([]RemoteRoute{route("ahmed.bnet")}, zones.New([]string{"costa.bnet", "bnet"}, nil)); len(got) != 1 {
		t.Fatalf("raiz declarada (bnet) devia aceitar ahmed.bnet: %+v", got)
	}
}

func TestDesiredTunnelsKeepsExposedNameWithoutParentZone(t *testing.T) {
	routes := []RemoteRoute{{Domain: "flowcore.ahmed.bnet.com", Owner: "Ahmed", NextHop: "10.234.2.140", Source: "a", State: "ok"}}
	got := Desired(routes, zones.New([]string{"xcosta.bnet.com"}, nil))
	if len(got) != 1 || got[0].Domain != "flowcore.ahmed.bnet.com" {
		t.Fatalf("nome sem zona-mae deve ter tunel proprio: %+v", got)
	}
}

package meshtunnel

import (
	"strings"
	"testing"
)

func TestDesiredTunnelsOnePerRemoteZone(t *testing.T) {
	routes := []remoteRoute{
		{Domain: "xcosta.bnet.com", Owner: "Daniel", NextHop: "", Source: "self", State: "ok"},
		{Domain: "ahmed.bnet.com", Owner: "Ahmed", NextHop: "10.234.2.140", NextHops: []string{"192.168.15.1:8531", "10.234.2.140", "10.234.2.140"}, Source: "10.234.2.140:8531", State: "ok"},
		{Domain: "flowcore.ahmed.bnet.com", Owner: "Ahmed", NextHop: "10.234.2.140", Source: "10.234.2.140:8531", State: "ok"},
		{Domain: "velho.bnet.com", Owner: "Velho", NextHop: "10.0.0.9", Source: "10.0.0.9:8531", State: "stale"},
		{Domain: "mau.bnet.com", Owner: "Mau", NextHop: "evil;include /etc/passwd", Source: "x", State: "ok"},
		{Domain: "app.xcosta.bnet.com", Owner: "Outro", NextHop: "10.0.0.5", Source: "10.0.0.5:8531", State: "ok"},
	}
	got := desiredTunnels(routes, meshScope([]string{"xcosta.bnet.com"}, nil))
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
	if got := strings.Join(certificateDomains(tunnel), ","); got != want {
		t.Fatalf("certificateDomains = %s, want %s", got, want)
	}
}

func TestCertificateNameChangesWithCoverage(t *testing.T) {
	a := Tunnel{Domain: "ahmed.bnet.com", Names: []string{"ahmed.bnet.com"}}
	b := Tunnel{Domain: "ahmed.bnet.com", Names: []string{"ahmed.bnet.com", "flowcore.ahmed.bnet.com"}}
	if certificateName(a) == certificateName(b) {
		t.Fatal("nomes novos tem de gerar um certificado novo (o antigo nao os cobre)")
	}
	if !strings.HasPrefix(certificateName(a), "ahmed.bnet.com-") {
		t.Fatalf("certificateName = %s", certificateName(a))
	}
}

func TestHostileRoutesNeverGetATunnel(t *testing.T) {
	route := func(domain string) remoteRoute {
		return remoteRoute{Domain: domain, Owner: "Mau", NextHop: "10.0.0.66", Source: "10.0.0.66:8531", State: "ok"}
	}
	routes := []remoteRoute{
		route("google.com"), route("www.google.com"), route("bnet.com"), route("com"),
		route("local.com"), route("admin.drcae.local.com"), route("xcosta.bnet.com"),
		route("app.xcosta.bnet.com"), route("flowcore.local.com"), route("nginx.bnet.com"),
	}
	allowed := meshScope([]string{"xcosta.bnet.com"}, []string{"local.com", "nginx.bnet.com"})
	if got := desiredTunnels(routes, allowed); len(got) != 0 {
		t.Fatalf("rotas fora da malha ou de nomes locais ganharam tunel: %+v", got)
	}
	// Pai de um so rotulo (costa.bnet -> bnet) so conta se declarado.
	if got := desiredTunnels([]remoteRoute{route("ahmed.bnet")}, meshScope([]string{"costa.bnet"}, nil)); len(got) != 0 {
		t.Fatalf("raiz de um rotulo nao declarada aceite: %+v", got)
	}
	if got := desiredTunnels([]remoteRoute{route("ahmed.bnet")}, meshScope([]string{"costa.bnet", "bnet"}, nil)); len(got) != 1 {
		t.Fatalf("raiz declarada (bnet) devia aceitar ahmed.bnet: %+v", got)
	}
}

func TestDesiredTunnelsKeepsExposedNameWithoutParentZone(t *testing.T) {
	routes := []remoteRoute{{Domain: "flowcore.ahmed.bnet.com", Owner: "Ahmed", NextHop: "10.234.2.140", Source: "a", State: "ok"}}
	got := desiredTunnels(routes, meshScope([]string{"xcosta.bnet.com"}, nil))
	if len(got) != 1 || got[0].Domain != "flowcore.ahmed.bnet.com" {
		t.Fatalf("nome sem zona-mae deve ter tunel proprio: %+v", got)
	}
}

func TestRenderBalancesAcrossAllChannels(t *testing.T) {
	tunnel := Tunnel{Domain: "ahmed.bnet.com", Owner: "Ahmed", Hops: []string{"10.234.2.140", "192.168.15.1"}, Token: "id.tok", PeerCA: "/etc/nginx/ssl/bindnet-peer-id/ca.crt"}
	site := render(tunnel)
	if strings.Contains(site, ":80 ") || strings.Contains(site, "proxy_pass http://") {
		t.Fatalf("o token nunca pode seguir em HTTP simples:\n%s", site)
	}
	for _, want := range []string{
		"upstream bindnet_tunnel_ahmed_bnet_com_443 {",
		"server 10.234.2.140:443 max_fails=1 fail_timeout=30s;",
		"server 192.168.15.1:443 max_fails=1 fail_timeout=30s;",
		"proxy_set_header X-Bindnet-Pairing id.tok;",
		"proxy_ssl_verify on;",
		"proxy_ssl_trusted_certificate /etc/nginx/ssl/bindnet-peer-id/ca.crt;",
		`server_name ~^(?:[a-z0-9-]+\.)*ahmed\.bnet\.com$;`,
		"proxy_pass https://bindnet_tunnel_ahmed_bnet_com_443;",
		"proxy_ssl_name $host;",
		"ssl_certificate /etc/nginx/ssl/" + certificateName(tunnel) + "/server.crt;",
		"proxy_next_upstream error timeout http_502 http_503 http_504;",
	} {
		if !strings.Contains(site, want) {
			t.Fatalf("site sem %q:\n%s", want, site)
		}
	}
}

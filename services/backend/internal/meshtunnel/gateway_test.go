package meshtunnel

import (
	"strings"
	"testing"
)

func TestDesiredTunnelsUseOwnerGateway(t *testing.T) {
	routes := []remoteRoute{
		// So pelo gateway (canal configurado pela URL): o tunel existe sem IP.
		{Domain: "ahmed.bnet.com", Owner: "Ahmed", NextHop: "https://ahmed.example.org", NextHops: []string{"https://ahmed.example.org"}, Source: "https://ahmed.example.org", State: "ok"},
		// Canal direto + gateway anunciado pelo dono (a dois saltos).
		{Domain: "ana.bnet.com", Owner: "Ana", NextHop: "10.0.0.9", Gateway: "https://ana.example.org", Source: "10.0.0.9:8531", State: "ok"},
		// Gateway dentro da malha e recusado; sem canal IP nao ha tunel.
		{Domain: "mau.bnet.com", Owner: "Mau", NextHop: "https://x.xcosta.bnet.com", Gateway: "https://evil.bnet.com", Source: "https://x.xcosta.bnet.com", State: "ok"},
	}
	got := desiredTunnels(routes, meshScope([]string{"xcosta.bnet.com"}, []string{"local.com"}))
	if len(got) != 2 {
		t.Fatalf("esperava 2 tuneis, veio %+v", got)
	}
	if got[0].Domain != "ahmed.bnet.com" || len(got[0].Hops) != 0 || got[0].Gateway != "https://ahmed.example.org" {
		t.Fatalf("tunel so por gateway inesperado: %+v", got[0])
	}
	if got[1].Domain != "ana.bnet.com" || strings.Join(got[1].Hops, ",") != "10.0.0.9" || got[1].Gateway != "https://ana.example.org" {
		t.Fatalf("tunel com gateway de reserva inesperado: %+v", got[1])
	}
}

func TestRenderGatewayVariants(t *testing.T) {
	onlyGateway := render(Tunnel{Domain: "ahmed.bnet.com", Owner: "Ahmed", Gateway: "https://ahmed.example.org"})
	if strings.Contains(onlyGateway, "upstream ") || !strings.Contains(onlyGateway, "proxy_set_header X-Bindnet-Host $host;") ||
		!strings.Contains(onlyGateway, "proxy_set_header Host ahmed.example.org;") || !strings.Contains(onlyGateway, "proxy_ssl_verify on;") {
		t.Fatalf("site so por gateway inesperado:\n%s", onlyGateway)
	}
	fallback := render(Tunnel{Domain: "ana.bnet.com", Owner: "Ana", Hops: []string{"10.0.0.9"}, Gateway: "https://ana.example.org:8443"})
	for _, text := range []string{"upstream bindnet_tunnel_ana_bnet_com_443", "error_page 502 504 = @bindnet_gateway;", "location @bindnet_gateway {", "set $bindnet_gateway https://ana.example.org:8443;", "proxy_set_header Host ana.example.org:8443;", "proxy_ssl_name ana.example.org;"} {
		if !strings.Contains(fallback, text) {
			t.Fatalf("falta %q no site:\n%s", text, fallback)
		}
	}
	direct := render(Tunnel{Domain: "ana.bnet.com", Owner: "Ana", Hops: []string{"10.0.0.9"}})
	if strings.Contains(direct, "bindnet_gateway") {
		t.Fatalf("site sem gateway nao deve ter reserva:\n%s", direct)
	}
}

func TestGatewayNamesOnlyConcreteOwnNames(t *testing.T) {
	names := gatewayNames(
		[]string{"xcosta.bnet.com", "bnet", "local.com"},
		[]gatewayName{{Name: "flowcore.xcosta.bnet.com", Subdomains: true}, {Name: "admin.bindnet.local.com"}, {Name: "bad name"}},
		[]string{"api.xcosta.bnet.com", "bindnet.local.com", "google.com"},
		[]string{"*.lab.xcosta.bnet.com"},
		[]string{"local.com"},
	)
	pattern := gatewayPattern(names)
	want := `^(?:api\.xcosta\.bnet\.com|flowcore\.xcosta\.bnet\.com|(?:[a-z0-9-]+\.)+flowcore\.xcosta\.bnet\.com|(?:[a-z0-9-]+\.)+lab\.xcosta\.bnet\.com)$`
	if pattern != want {
		t.Fatalf("pattern = %s\nwant      %s", pattern, want)
	}
	site := renderGateway("https://daniel.example.org", names, nil, "8531", "8090")
	for _, text := range []string{`server_name ~^mesh-gateway\.bindnet\.internal$;`, want, "return 421;", "proxy_pass http://10.91.0.1:8531/discover/routes;", "proxy_pass http://10.91.0.1:8090/api/mesh/ca;"} {
		if !strings.Contains(site, text) {
			t.Fatalf("falta %q no gateway:\n%s", text, site)
		}
	}
	if empty := renderGateway("https://daniel.example.org", nil, nil, "8531", "8090"); strings.Contains(empty, "proxy_pass https://127.0.0.1") {
		t.Fatalf("gateway sem nomes nao pode encaminhar:\n%s", empty)
	}
}

// Ficheiros: o envio entre pares e o link publico de ficheiros/caixas passam
// pelo gateway com o limite de 128 MB (o resto de /_bindnet/pairing/ fica a 64k).
func TestRenderGatewayRoutesFiles(t *testing.T) {
	out := renderGateway("https://pangolin.example", nil, nil, "8081", "8090")
	for _, want := range []string{
		"location ~ ^/_bindnet/pairing/[0-9a-f-]+/files/",
		"rewrite ^/_bindnet/pairing/(.*)$ /api/mesh/pairing/$1 break;",
		"location ~ ^/_bindnet/files/(s|box)/[A-Za-z0-9_-]+$",
		"rewrite ^/_bindnet/files/(.*)$ /api/files/pub/$1 break;",
		"client_max_body_size 64k;",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("gateway sem %q", want)
		}
	}
}

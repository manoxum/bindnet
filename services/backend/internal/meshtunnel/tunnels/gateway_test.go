package tunnels

import (
	"strings"
	"testing"

	"bindnet/backend/internal/meshtunnel/zones"
)

func TestDesiredTunnelsUseOwnerGateway(t *testing.T) {
	routes := []RemoteRoute{
		// So pelo gateway (canal configurado pela URL): o tunel existe sem IP.
		{Domain: "ahmed.bnet.com", Owner: "Ahmed", NextHop: "https://ahmed.example.org", NextHops: []string{"https://ahmed.example.org"}, Source: "https://ahmed.example.org", State: "ok"},
		// Canal direto + gateway anunciado pelo dono (a dois saltos).
		{Domain: "ana.bnet.com", Owner: "Ana", NextHop: "10.0.0.9", Gateway: "https://ana.example.org", Source: "10.0.0.9:8531", State: "ok"},
		// Gateway dentro da malha e recusado; sem canal IP nao ha tunel.
		{Domain: "mau.bnet.com", Owner: "Mau", NextHop: "https://x.xcosta.bnet.com", Gateway: "https://evil.bnet.com", Source: "https://x.xcosta.bnet.com", State: "ok"},
	}
	got := Desired(routes, zones.New([]string{"xcosta.bnet.com"}, []string{"local.com"}))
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
	onlyGateway := Render(Tunnel{Domain: "ahmed.bnet.com", Owner: "Ahmed", Gateway: "https://ahmed.example.org"})
	if strings.Contains(onlyGateway, "upstream ") || !strings.Contains(onlyGateway, "proxy_set_header X-Bindnet-Host $host;") ||
		!strings.Contains(onlyGateway, "proxy_set_header Host ahmed.example.org;") || !strings.Contains(onlyGateway, "proxy_ssl_verify on;") {
		t.Fatalf("site so por gateway inesperado:\n%s", onlyGateway)
	}
	fallback := Render(Tunnel{Domain: "ana.bnet.com", Owner: "Ana", Hops: []string{"10.0.0.9"}, Gateway: "https://ana.example.org:8443"})
	for _, text := range []string{"upstream bindnet_tunnel_ana_bnet_com_443", "error_page 502 504 = @bindnet_gateway;", "location @bindnet_gateway {", "set $bindnet_gateway https://ana.example.org:8443;", "proxy_set_header Host ana.example.org:8443;", "proxy_ssl_name ana.example.org;"} {
		if !strings.Contains(fallback, text) {
			t.Fatalf("falta %q no site:\n%s", text, fallback)
		}
	}
	direct := Render(Tunnel{Domain: "ana.bnet.com", Owner: "Ana", Hops: []string{"10.0.0.9"}})
	if strings.Contains(direct, "bindnet_gateway") {
		t.Fatalf("site sem gateway nao deve ter reserva:\n%s", direct)
	}
}

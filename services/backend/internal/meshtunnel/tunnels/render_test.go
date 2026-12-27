package tunnels

import (
	"strings"
	"testing"
)

func TestCertificateNameChangesWithCoverage(t *testing.T) {
	a := Tunnel{Domain: "ahmed.bnet.com", Names: []string{"ahmed.bnet.com"}}
	b := Tunnel{Domain: "ahmed.bnet.com", Names: []string{"ahmed.bnet.com", "flowcore.ahmed.bnet.com"}}
	if CertificateName(a) == CertificateName(b) {
		t.Fatal("nomes novos tem de gerar um certificado novo (o antigo nao os cobre)")
	}
	if !strings.HasPrefix(CertificateName(a), "ahmed.bnet.com-") {
		t.Fatalf("certificateName = %s", CertificateName(a))
	}
}

func TestRenderBalancesAcrossAllChannels(t *testing.T) {
	tunnel := Tunnel{Domain: "ahmed.bnet.com", Owner: "Ahmed", Hops: []string{"10.234.2.140", "192.168.15.1"}, Token: "id.tok", PeerCA: "/etc/nginx/ssl/bindnet-peer-id/ca.crt"}
	site := Render(tunnel)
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
		"ssl_certificate /etc/nginx/ssl/" + CertificateName(tunnel) + "/server.crt;",
		"proxy_next_upstream error timeout http_502 http_503 http_504;",
	} {
		if !strings.Contains(site, want) {
			t.Fatalf("site sem %q:\n%s", want, site)
		}
	}
}

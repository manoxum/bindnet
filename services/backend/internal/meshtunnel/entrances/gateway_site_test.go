package entrances

import (
	"strings"
	"testing"
)

func TestGatewayNamesOnlyConcreteOwnNames(t *testing.T) {
	names := OwnNames(
		[]string{"xcosta.bnet.com", "bnet", "local.com"},
		[]Name{{Name: "flowcore.xcosta.bnet.com", Subdomains: true}, {Name: "admin.bindnet.local.com"}, {Name: "bad name"}},
		[]string{"api.xcosta.bnet.com", "bindnet.local.com", "google.com"},
		[]string{"*.lab.xcosta.bnet.com"},
		[]string{"local.com"},
	)
	pattern := pattern(names)
	want := `^(?:api\.xcosta\.bnet\.com|flowcore\.xcosta\.bnet\.com|(?:[a-z0-9-]+\.)+flowcore\.xcosta\.bnet\.com|(?:[a-z0-9-]+\.)+lab\.xcosta\.bnet\.com)$`
	if pattern != want {
		t.Fatalf("pattern = %s\nwant      %s", pattern, want)
	}
	site := RenderGateway("https://daniel.example.org", names, nil, "8531", "8090")
	for _, text := range []string{`server_name ~^mesh-gateway\.bindnet\.internal$;`, want, "return 421;", "proxy_pass http://10.91.0.1:8531/discover/routes;", "proxy_pass http://10.91.0.1:8090/api/mesh/ca;"} {
		if !strings.Contains(site, text) {
			t.Fatalf("falta %q no gateway:\n%s", text, site)
		}
	}
	if empty := RenderGateway("https://daniel.example.org", nil, nil, "8531", "8090"); strings.Contains(empty, "proxy_pass https://127.0.0.1") {
		t.Fatalf("gateway sem nomes nao pode encaminhar:\n%s", empty)
	}
}

// Ficheiros: o envio entre pares e o link publico de ficheiros/caixas passam
// pelo gateway com o limite de 128 MB (o resto de /_bindnet/pairing/ fica a 64k).
func TestRenderGatewayRoutesFiles(t *testing.T) {
	out := RenderGateway("https://pangolin.example", nil, nil, "8081", "8090")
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

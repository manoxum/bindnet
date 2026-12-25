package meshtunnel

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bindnet/backend/internal/pairing"
)

func TestSiteNamesKnowWhichHaveTLS(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "sites-enabled"), 0o755); err != nil {
		t.Fatal(err)
	}
	site := `
# server { server_name comentado.local.com; }
server { listen 80; server_name app.local.com *.app.local.com; location / { if ($a) { return 301; } } }
server {
    listen [::]:443 ssl;
    server_name app.local.com
        extra.local.com;
}
server { listen 80; server_name velho.local; }
server { listen 443 ssl; server_name ~^(?<s>.*)regex\.com$; }`
	if err := os.WriteFile(filepath.Join(root, "sites-enabled", "app"), []byte(site), 0o644); err != nil {
		t.Fatal(err)
	}
	// Ligacao com o caminho do contentor do nginx, como as antigas.
	if err := os.MkdirAll(filepath.Join(root, "sites-available"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "sites-available", "ligado"), []byte("server { listen 443 ssl; server_name ligado.local.com; }"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/etc/nginx/sites-available/ligado", filepath.Join(root, "sites-enabled", "ligado")); err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, name := range siteNames(root) {
		if domainPattern.MatchString(name.Name) {
			got[name.Name] = got[name.Name] || name.TLS
		}
	}
	want := map[string]bool{"app.local.com": true, "extra.local.com": true, "velho.local": false, "ligado.local.com": true}
	if len(got) != len(want) {
		t.Fatalf("nomes = %v", got)
	}
	for name, tls := range want {
		if value, ok := got[name]; !ok || value != tls {
			t.Errorf("%s: tls = %v, %v", name, value, ok)
		}
	}
}

// Sem celular emparelhado o canal direto nao abre nenhum nome local; com ele,
// um site so em HTTP e pedido em HTTP e nunca cai no default_server.
func TestDirectSiteServesPhones(t *testing.T) {
	if closed := renderDirect(nil, nil, "8090"); strings.Contains(closed, "bindnet_target") {
		t.Fatalf("sem celular o canal nao pode encaminhar:\n%s", closed)
	}
	catalog := []pairing.ResolvedName{{Name: "app.local.com", TLS: true, Subdomains: true}, {Name: "velho.local"}}
	all := concreteNames(catalog, func(pairing.ResolvedName) bool { return true })
	plain := concreteNames(catalog, func(n pairing.ResolvedName) bool { return !n.TLS })
	site := renderDirect(all, plain, "8090")
	for _, want := range []string{
		`!~* "^(?:app\.local\.com|(?:[a-z0-9-]+\.)+app\.local\.com|velho\.local)$") { return 421; }`,
		`~* "^(?:velho\.local)$") { set $bindnet_origin http://127.0.0.1:80; }`,
		"auth_request /_bindnet_authz;",
		"location = /_bindnet/app/bindnet.apk {",
		`server_name "~^\d{1,3}(?:\.\d{1,3}){3}$";`,
	} {
		if !strings.Contains(site, want) {
			t.Errorf("canal direto sem %q", want)
		}
	}
	if out := os.Getenv("BINDNET_DUMP_SITES"); out != "" {
		_ = os.WriteFile(filepath.Join(out, "direct"), []byte(site), 0o644)
		_ = os.WriteFile(filepath.Join(out, "gateway"), []byte(renderGateway("https://g.example", all, plain, "8531", "8090")), 0o644)
	}
}

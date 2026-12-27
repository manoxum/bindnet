package localsites

import (
	"os"
	"path/filepath"
	"testing"

	"bindnet/backend/internal/meshtunnel/zones"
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
	for _, name := range Names(root) {
		if zones.DomainPattern.MatchString(name.Name) {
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

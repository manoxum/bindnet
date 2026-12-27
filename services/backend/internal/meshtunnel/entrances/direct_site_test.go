package entrances

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bindnet/backend/internal/pairing"
)

// Sem celular emparelhado o canal direto nao abre nenhum nome local; com ele,
// um site so em HTTP e pedido em HTTP e nunca cai no default_server.
func TestDirectSiteServesPhones(t *testing.T) {
	if closed := RenderDirect(nil, nil, "8090"); strings.Contains(closed, "bindnet_target") {
		t.Fatalf("sem celular o canal nao pode encaminhar:\n%s", closed)
	}
	catalog := []pairing.ResolvedName{{Name: "app.local.com", TLS: true, Subdomains: true}, {Name: "velho.local"}}
	all := ConcreteNames(catalog, func(pairing.ResolvedName) bool { return true })
	plain := ConcreteNames(catalog, func(n pairing.ResolvedName) bool { return !n.TLS })
	site := RenderDirect(all, plain, "8090")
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
		_ = os.WriteFile(filepath.Join(out, "gateway"), []byte(RenderGateway("https://g.example", all, plain, "8531", "8090")), 0o644)
	}
}

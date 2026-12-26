package integrationsites

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func validSpec() Spec {
	return Spec{Ref: "clx123abc", Domains: []string{"App.Loja.local.com"}, Alias: "loja-app", Port: 3000, SSL: "bindnet", ForceHTTPS: true}
}

func TestValidateRejectsDangerousInput(t *testing.T) {
	s := validSpec()
	if err := s.Validate(); err != nil || s.Domains[0] != "app.loja.local.com" {
		t.Fatalf("spec valida: %v %v", err, s.Domains)
	}
	bad := []func(*Spec){
		func(s *Spec) { s.Alias = "10.91.0.1" },
		func(s *Spec) { s.Alias = "backend" },
		func(s *Spec) { s.Alias = "bindnet-frontend-1" },
		func(s *Spec) { s.Domains = []string{"*.local.com"} },
		func(s *Spec) { s.Domains = []string{"*.bindnet.local.com"} },
		func(s *Spec) { s.Domains = []string{"admin.bindnet.local.com"} },
		func(s *Spec) { s.Domains = []string{"semponto"} },
		func(s *Spec) { s.SSL = "letsencrypt" },
		func(s *Spec) { s.Ref = "../etc" },
		func(s *Spec) { s.Routes = []Route{{Path: "/x;evil"}} },
		func(s *Spec) { s.Routes = []Route{{Path: "/a", Profile: "shell"}} },
		func(s *Spec) { s.ReadTimeout = 999999 },
	}
	for i, mutate := range bad {
		s := validSpec()
		mutate(&s)
		if s.Validate() == nil {
			t.Errorf("caso %d devia falhar: %+v", i, s)
		}
	}
	shared := validSpec()
	shared.Domains = []string{"app.loja.local.com", "api.loja.local.com"}
	shared.Wildcard = "*.loja.local.com"
	if err := shared.Validate(); err != nil {
		t.Fatalf("curinga partilhado deve ser aceite: %v", err)
	}
	if name, domains := CertificateFor(shared, "kxf-x"); name != "kxf-wild-loja-local-com" || len(domains) != 2 || domains[0] != "*.loja.local.com" {
		t.Fatalf("CertificateFor = %s %v", name, domains)
	}
	for _, wildcard := range []string{"*.outra.local.com", "*.local.com", "*.bindnet.local.com"} {
		bad := validSpec()
		bad.Wildcard = wildcard
		if bad.Validate() == nil {
			t.Errorf("curinga %s devia falhar", wildcard)
		}
	}
	wild := validSpec()
	wild.Domains = []string{"*.loja.local.com"}
	if err := wild.Validate(); err != nil {
		t.Fatalf("curinga por stack deve ser aceite: %v", err)
	}
}

func TestRenderProfilesAndRedirect(t *testing.T) {
	s := validSpec()
	s.Routes = []Route{{Path: "/events", Profile: "sse"}, {Path: "/ws", Profile: "websocket"}, {Path: "/upload", Profile: "upload", BodySize: 512}}
	_ = s.Validate()
	out := Render(s, "kxf-clx123abc", "/etc/nginx/ssl/kxf-clx123abc/server.crt", "/etc/nginx/ssl/kxf-clx123abc/server.key")
	for _, want := range []string{
		"# bindnet-integration-site:kxf-clx123abc", "return 308 https://$host$request_uri;", "listen 443 ssl;",
		"location /events {", "proxy_buffering off;", "location /ws {", "proxy_set_header Upgrade $http_upgrade;",
		"proxy_request_buffering off;", "client_max_body_size 512m;", "location / {", "set $upstream_app http://loja-app:3000;",
		"server_name app.loja.local.com;",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("falta %q em:\n%s", want, out)
		}
	}
	if strings.Count(out, "{") != strings.Count(out, "}") {
		t.Fatal("chavetas desequilibradas")
	}
}

type fakeCerts struct{ issued, removed []string }

func (f *fakeCerts) Ensure(_ context.Context, name string, _ []string) (string, string, bool, error) {
	f.issued = append(f.issued, name)
	return "/etc/nginx/ssl/" + name + "/server.crt", "/etc/nginx/ssl/" + name + "/server.key", true, nil
}
func (f *fakeCerts) Remove(_ context.Context, name string) error {
	f.removed = append(f.removed, name)
	return nil
}

func TestLegacyAdoptionConflictsAndSweep(t *testing.T) {
	root := t.TempDir()
	edge := newFakeEdge()
	legacyDir := "kxf-" + strings.Repeat("a", 64)
	orphanDir := "kxf-" + strings.Repeat("b", 40)
	oldOrphan := "kaxafirme-cmwxonhev000dpb01zi7b8ztj"
	for _, d := range []string{legacyDir, orphanDir, oldOrphan, "kxf-clx123abc"} {
		_ = os.MkdirAll(filepath.Join(root, "ssl", d), 0o755)
	}
	edge.files["loja"] = legacyMarker("clx123abc") + "\nserver { server_name app.loja.local.com; ssl_certificate /etc/nginx/ssl/" + legacyDir + "/server.crt; }\n"
	edge.enabled["loja"] = true
	edge.files["outro"] = "server { server_name ocupado.local.com; }\n"
	edge.enabled["outro"] = true
	svc := &Service{edge: edge, root: root}

	legacy, err := svc.findLegacy("clx123abc")
	if err != nil || len(legacy) != 1 || legacy[0].name != "loja" {
		t.Fatalf("findLegacy = %+v, %v", legacy, err)
	}
	if _, err := svc.sitesToReplace(context.Background(), "t", SiteName("clx123abc"), legacy, []string{"app.loja.local.com"}, nil); err != nil {
		t.Fatalf("o site antigo da mesma publicação não é conflito: %v", err)
	}
	if _, err := svc.sitesToReplace(context.Background(), "t", SiteName("clx123abc"), legacy, []string{"ocupado.local.com"}, nil); err == nil {
		t.Fatal("domínio de outro site ativo deve ser conflito")
	}
	_ = os.MkdirAll(filepath.Join(root, "conf.d"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "conf.d", "painel.conf"), []byte("server {\n    server_name painel.local.com;\n}\n"), 0o644)
	if _, err := svc.sitesToReplace(context.Background(), "t", SiteName("clx123abc"), legacy, []string{"painel.local.com"}, nil); err == nil {
		t.Fatal("server_name de conf.d deve ser conflito")
	}
	svc.sweepLegacyCertificates()
	if _, err := os.Stat(filepath.Join(root, "ssl", legacyDir)); err != nil {
		t.Fatal("pasta ainda referenciada não pode ser apagada")
	}
	if _, err := os.Stat(filepath.Join(root, "ssl", orphanDir)); !os.IsNotExist(err) {
		t.Fatal("pasta kxf-<sha256> órfã deve ser apagada")
	}
	if _, err := os.Stat(filepath.Join(root, "ssl", oldOrphan)); !os.IsNotExist(err) {
		t.Fatal("pasta kaxafirme-<id> órfã deve ser apagada")
	}
	if _, err := os.Stat(filepath.Join(root, "ssl", "kxf-clx123abc")); err != nil {
		t.Fatal("pastas novas (kxf-<ref>) nunca são varridas")
	}
}

func TestCheckDomainsAndSuggestion(t *testing.T) {
	checks := CheckDomains([]string{"app.loja.local.com", "*.loja.local.com", "api.costa.bnet", "exemplo.org"}, []string{"local.com", "local"}, []string{"bnet"})
	if !checks[0].Local || checks[0].Zone != "local.com" || !checks[1].Local || !checks[2].Local || checks[3].Local {
		t.Fatalf("checks = %+v", checks)
	}
	if got := SuggestDomain("Web_App", "Loja", []string{"local", "local.com"}); got != "web-app.loja.local.com" {
		t.Fatalf("sugestão = %s", got)
	}
}

package exposure

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestMeshZonesKeepsOnlyConcreteZones(t *testing.T) {
	got := MeshZones("xcosta.bnet.com, bnet, *.costa.bnet, xcosta.bnet.com")
	if want := []string{"xcosta.bnet.com", "costa.bnet"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("zonas = %v, esperava %v", got, want)
	}
}

func TestBuildFQDN(t *testing.T) {
	if fqdn, err := BuildFQDN(" Tomatos ", "xcosta.bnet.com"); err != nil || fqdn != "tomatos.xcosta.bnet.com" {
		t.Fatalf("fqdn = %q, %v", fqdn, err)
	}
	if fqdn, err := BuildFQDN("admin.drcae", "xcosta.bnet.com"); err != nil || fqdn != "admin.drcae.xcosta.bnet.com" {
		t.Fatalf("fqdn multi-rotulo = %q, %v", fqdn, err)
	}
	for _, bad := range []string{"", "a b", "-x", "x;y", "a..b", "x$host"} {
		if _, err := BuildFQDN(bad, "xcosta.bnet.com"); err == nil {
			t.Fatalf("nome %q devia ser recusado", bad)
		}
	}
}

func TestAutoNameUsesMostSpecificLocalTLD(t *testing.T) {
	tlds := []string{"local.com", "finstp.st", "sgdp.finstp.st"}
	cases := map[string]string{
		"admin.drcae.local.com": "admin.drcae",
		"db.sgdp.finstp.st":     "db",
		"provider.finstp.st":    "provider",
	}
	for service, want := range cases {
		if got, ok := AutoName(service, tlds); !ok || got != want {
			t.Fatalf("AutoName(%s) = %q,%v; esperava %q", service, got, ok, want)
		}
	}
	if _, ok := AutoName("console.local", tlds); ok {
		t.Fatal("servico fora dos TLDs locais nao pode ter nome automatico")
	}
}

func TestDesiredAutoSkipsInternalAndMeshNames(t *testing.T) {
	hosts := []string{"admin.drcae.local.com", "bindnet.local.com", "x.xcosta.bnet.com", "console.local"}
	got := desiredAuto(hosts, []string{"local.com"}, []string{"xcosta.bnet.com"})
	want := map[string]string{"admin.drcae.xcosta.bnet.com": "admin.drcae.local.com"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("desejado = %v, esperava %v", got, want)
	}
}

func TestRenderPicksUpstreamByOriginTLS(t *testing.T) {
	tls := render("tomatos.xcosta.bnet.com", "api.tomatos.local.com", true)
	for _, want := range []string{
		"server_name tomatos.xcosta.bnet.com;",
		"proxy_pass https://127.0.0.1:443;",
		"proxy_ssl_name api.tomatos.local.com;",
		"proxy_set_header Host api.tomatos.local.com;",
		"ssl_certificate /etc/nginx/ssl/tomatos.xcosta.bnet.com/server.crt;",
	} {
		if !strings.Contains(tls, want) {
			t.Fatalf("config TLS sem %q:\n%s", want, tls)
		}
	}
	plain := render("tomatos.xcosta.bnet.com", "api.tomatos.local.com", false)
	if !strings.Contains(plain, "proxy_pass http://127.0.0.1:80;") || strings.Contains(plain, "proxy_ssl_name") {
		t.Fatalf("config sem TLS na origem errada:\n%s", plain)
	}
}

func TestSiteInfoDetectsUseAndTLS(t *testing.T) {
	root := t.TempDir()
	enabled := filepath.Join(root, "sites-enabled")
	if err := os.MkdirAll(enabled, 0755); err != nil {
		t.Fatal(err)
	}
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(enabled, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("tomatos", "server {\n listen 80;\n server_name api.tomatos.local.com;\n return 308 https://$host;\n}\nserver {\n listen 443 ssl;\n server_name api.tomatos.local.com;\n location / { proxy_pass http://x; }\n}\n")
	write("plain", "server {\n listen 80;\n server_name plain.local.com; # listen 443 ssl;\n}\n")
	write(siteFilePrefix+"tomatos.xcosta.bnet.com", "server { server_name tomatos.xcosta.bnet.com; listen 443 ssl; }")

	if used, tls, _ := siteInfo(root, "api.tomatos.local.com"); !used || !tls {
		t.Fatalf("api.tomatos: used=%v tls=%v", used, tls)
	}
	if used, tls, _ := siteInfo(root, "plain.local.com"); !used || tls {
		t.Fatalf("plain: used=%v tls=%v (comentario nao conta)", used, tls)
	}
	if used, _, _ := siteInfo(root, "tomatos.xcosta.bnet.com"); used {
		t.Fatal("sites da propria exposicao nao contam como conflito")
	}
}

func TestPrepareRejectsInactiveService(t *testing.T) {
	root := t.TempDir()
	available := filepath.Join(root, "sites-available")
	if err := os.MkdirAll(available, 0755); err != nil {
		t.Fatal(err)
	}
	// Site so em sites-available (desativado): o nginx nao o atende.
	if err := os.WriteFile(filepath.Join(available, "old"), []byte("server { listen 80; server_name old.local.com; }"), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NGINX_CONFIG_PATH", root)
	s := &Service{root: root, ensureCert: func(string, []string) error { return nil }}
	err := s.prepare(context.Background(), "old.local.com", "old.xcosta.bnet.com", []string{"xcosta.bnet.com"}, map[string]bool{})
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("esperava ErrInvalid para site desativado, veio %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(available, siteFileName("old.xcosta.bnet.com"))); !os.IsNotExist(statErr) {
		t.Fatal("nenhum site de exposicao devia ter sido gravado")
	}
}

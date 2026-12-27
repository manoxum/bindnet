package sites

import (
	"os"
	"path/filepath"
	"testing"
)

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
	write(filePrefix+"tomatos.xcosta.bnet.com", "server { server_name tomatos.xcosta.bnet.com; listen 443 ssl; }")

	if used, tls, _ := Info(root, "api.tomatos.local.com", false); !used || !tls {
		t.Fatalf("api.tomatos: used=%v tls=%v", used, tls)
	}
	if used, tls, _ := Info(root, "plain.local.com", false); !used || tls {
		t.Fatalf("plain: used=%v tls=%v (comentario nao conta)", used, tls)
	}
	if used, _, _ := Info(root, "tomatos.xcosta.bnet.com", false); used {
		t.Fatal("sites da propria exposicao nao contam como conflito")
	}
}

func TestSiteInfoZoneAndBrokenAbsoluteLinks(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"sites-available", "sites-enabled"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0755); err != nil {
			t.Fatal(err)
		}
	}
	site := "server {\n listen 443 ssl;\n server_name flowcore.local.com *.flowcore.local.com;\n}\n"
	if err := os.WriteFile(filepath.Join(root, "sites-available", "flowcore.local.com"), []byte(site), 0644); err != nil {
		t.Fatal(err)
	}
	// Como o nginx-ui faz: link absoluto, partido dentro da montagem do backend.
	if err := os.Symlink("/etc/nginx/sites-available/flowcore.local.com", filepath.Join(root, "sites-enabled", "flowcore.local.com")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/etc/nginx/sites-available/gone", filepath.Join(root, "sites-enabled", "gone")); err != nil {
		t.Fatal(err)
	}
	used, tls, err := Info(root, "flowcore.local.com", true)
	if err != nil || !used || !tls {
		t.Fatalf("zona via link absoluto: used=%v tls=%v err=%v", used, tls, err)
	}
	if used, _, _ := Info(root, "other.local.com", true); used {
		t.Fatal("zona inexistente nao pode contar como usada")
	}
}

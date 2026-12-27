package publishing

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"bindnet/backend/internal/integrationsites/sitespec"
)

func TestAvailabilityAndReplace(t *testing.T) {
	ctx := context.Background()
	edge, root := newFakeEdge(), t.TempDir()
	for name, content := range map[string]string{
		"manual":    "server { server_name App.local.com www.local.com; }\n",
		"desligado": "server { server_name livre.local.com; }\n",
	} {
		edge.files[name] = content
		edge.enabled[name] = name == "manual"
	}
	edge.files["painel-app"] = "# bindnet-app: kaxafirme\nserver { server_name kaxafirme.local.com; }\n"
	edge.files["tunel"] = "# Gerado pelo Bindnet: tunel\nserver { server_name tunel.local.com; }\n"
	edge.enabled["painel-app"], edge.enabled["tunel"] = true, true
	_ = os.MkdirAll(filepath.Join(root, "conf.d"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "conf.d", "x.conf"), []byte("server {\n  server_name conf.local.com;\n}\n"), 0o644)
	svc := &Service{Edge: edge, root: root}

	checks, err := svc.Availability(ctx, "t", "", []string{
		"app.local.com", "livre.local.com", "kaxafirme.local.com", "tunel.local.com", "conf.local.com", "bindnet.local.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	if c := checks[0]; c.Available || len(c.Sites) != 1 || !c.Sites[0].Replaceable || len(c.Sites[0].ServerNames) != 2 {
		t.Fatalf("site manual: %+v", c)
	}
	if !checks[1].Available {
		t.Fatalf("um site desativado não ocupa o domínio: %+v", checks[1])
	}
	for i, reason := range map[int]string{2: blockedApp, 3: blockedBindnet, 4: blockedConfig} {
		if c := checks[i]; c.Available || c.Sites[0].Replaceable || c.Sites[0].Reason != reason {
			t.Errorf("%s devia estar protegido (%s): %+v", c.Domain, reason, c)
		}
	}
	if checks[5].Available || !checks[5].Reserved {
		t.Fatalf("domínio do painel: %+v", checks[5])
	}

	if names, err := svc.sitesToReplace(ctx, "t", "kxf-a", nil, []string{"app.local.com"}, []string{"manual", "alheio"}); err != nil || len(names) != 1 || names[0] != "manual" {
		t.Fatalf("só os sites em conflito são desativados: %v %v", names, err)
	}
	for _, domains := range [][]string{{"kaxafirme.local.com"}, {"conf.local.com"}} {
		if _, err := svc.sitesToReplace(ctx, "t", "kxf-a", nil, domains, []string{"painel-app", "conf.d/x.conf"}); !errors.Is(err, ErrConflict) {
			t.Fatalf("%v é protegido mesmo com confirmação: %v", domains, err)
		}
	}

	_, err = svc.sitesToReplace(ctx, "t", "kxf-a", nil, []string{"app.local.com"}, nil)
	var conflict *ConflictError
	if !errors.As(err, &conflict) || len(conflict.Domains) != 1 || conflict.Domains[0].Sites[0].Name != "manual" {
		t.Fatalf("o conflito deve dizer que site ocupa o domínio: %v", err)
	}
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
	svc := &Service{Edge: edge, root: root}

	legacy, err := svc.findLegacy("clx123abc")
	if err != nil || len(legacy) != 1 || legacy[0].name != "loja" {
		t.Fatalf("findLegacy = %+v, %v", legacy, err)
	}
	if _, err := svc.sitesToReplace(context.Background(), "t", sitespec.SiteName("clx123abc"), legacy, []string{"app.loja.local.com"}, nil); err != nil {
		t.Fatalf("o site antigo da mesma publicação não é conflito: %v", err)
	}
	if _, err := svc.sitesToReplace(context.Background(), "t", sitespec.SiteName("clx123abc"), legacy, []string{"ocupado.local.com"}, nil); err == nil {
		t.Fatal("domínio de outro site ativo deve ser conflito")
	}
	_ = os.MkdirAll(filepath.Join(root, "conf.d"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "conf.d", "painel.conf"), []byte("server {\n    server_name painel.local.com;\n}\n"), 0o644)
	if _, err := svc.sitesToReplace(context.Background(), "t", sitespec.SiteName("clx123abc"), legacy, []string{"painel.local.com"}, nil); err == nil {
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

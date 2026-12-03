package localservices

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFreshInstallAndRestartPreserveOperatorChanges(t *testing.T) {
	root := t.TempDir()
	for _, s := range sites {
		if err := install(root, s); err != nil {
			t.Fatal(err)
		}
		content, err := os.ReadFile(filepath.Join(root, "sites-enabled", s.name))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(content), "listen 443 ssl;") {
			t.Fatal("HTTPS ausente")
		}
		occupied, err := conflicts(root, s)
		if err != nil || !occupied {
			t.Fatalf("site não reconhecido: %v", err)
		}
		path := filepath.Join(root, "sites-available", s.name)
		if err := os.WriteFile(path, []byte("configuração do operador"), 0644); err != nil {
			t.Fatal(err)
		}
		if err := install(root, s); err != nil {
			t.Fatal(err)
		}
		content, _ = os.ReadFile(path)
		if string(content) != "configuração do operador" {
			t.Fatal("site existente sobrescrito")
		}
	}
}

func TestExistingSiteUnderAnotherNameIsPreserved(t *testing.T) {
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, "sites-enabled"), 0755)
	os.WriteFile(filepath.Join(root, "sites-enabled", "@"), []byte("# server_name nginx.local.com;\nserver { server_name admin.bindnet.local.com; }"), 0644)
	occupied, err := conflicts(root, sites[0])
	if err != nil || !occupied {
		t.Fatalf("conflito não identificado: %v", err)
	}
	occupied, err = conflicts(root, sites[1])
	if err != nil || occupied {
		t.Fatalf("comentário tratado como site: %v", err)
	}
}

func TestDisabledSiteIsNotReenabled(t *testing.T) {
	root := t.TempDir()
	s := sites[0]
	if err := install(root, s); err != nil {
		t.Fatal(err)
	}
	os.Remove(filepath.Join(root, "sites-enabled", s.name))
	if err := install(root, s); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(root, "sites-enabled", s.name)); !os.IsNotExist(err) {
		t.Fatal("site desativado foi reativado")
	}
}

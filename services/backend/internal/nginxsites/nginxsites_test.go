package nginxsites

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func testManager(t *testing.T, fail *bool) *Manager {
	m := &Manager{root: t.TempDir()}
	m.activate = func(context.Context) error {
		if *fail {
			return errors.New("nginx: [emerg] teste")
		}
		return nil
	}
	return m
}

func TestSaveEnableAndRollback(t *testing.T) {
	fail := false
	m := testManager(t, &fail)
	ctx := context.Background()
	if err := m.Save(ctx, "app.local.com", "# Gerado pelo Bindnet\nserver { server_name app.local.com; }\n", true); err != nil {
		t.Fatal(err)
	}
	sites, _ := m.List()
	if len(sites) != 1 || !sites[0].Enabled || sites[0].ManagedBy != "bindnet" || sites[0].ServerNames[0] != "app.local.com" {
		t.Fatalf("lista inesperada: %+v", sites)
	}
	fail = true
	if err := m.Save(ctx, "app.local.com", "quebrado", true); !errors.Is(err, ErrInvalid) {
		t.Fatalf("esperava recusa do nginx: %v", err)
	}
	content, _ := m.Read("app.local.com")
	if content == "quebrado" {
		t.Fatal("rollback nao restaurou o conteudo")
	}
	if err := m.Save(ctx, "novo", "x", true); err == nil {
		t.Fatal("esperava falha")
	}
	if _, err := os.Stat(filepath.Join(m.root, "sites-available", "novo")); !os.IsNotExist(err) {
		t.Fatal("site novo recusado deveria ser removido")
	}
	fail = false
	if err := m.Delete(ctx, "app.local.com"); !errors.Is(err, ErrConflict) {
		t.Fatalf("site ativo nao deveria ser removido: %v", err)
	}
	if err := m.SetEnabled(ctx, "app.local.com", false); err != nil {
		t.Fatal(err)
	}
	if err := m.Delete(ctx, "app.local.com"); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidNames(t *testing.T) {
	fail := false
	m := testManager(t, &fail)
	for _, name := range []string{"", "..", "../x", "a/b", ".hidden", "a..b"} {
		if err := m.Save(context.Background(), name, "x", false); !errors.Is(err, ErrInvalid) {
			t.Fatalf("nome %q aceite", name)
		}
	}
}

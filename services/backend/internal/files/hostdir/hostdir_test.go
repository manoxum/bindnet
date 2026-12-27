package hostdir

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCleanFolder(t *testing.T) {
	ok := map[string]string{"": "", ".": "", "/fotos/": "fotos", "a\\b": "a/b", "a/./b": "a/b"}
	for in, want := range ok {
		if got, err := CleanFolder(in); err != nil || got != want {
			t.Errorf("cleanFolder(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"..", "../etc", "a/../../x", "a\x00b"} {
		if _, err := CleanFolder(bad); err == nil {
			t.Errorf("cleanFolder(%q) devia falhar", bad)
		}
	}
}

func TestHostDirCreateWriteAndConfinement(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	h := HostDir{Root: root}
	if rel, err := h.Create("Fotos/2026"); err != nil || rel != "Fotos/2026" {
		t.Fatalf("Create = %q, %v", rel, err)
	}
	for i, want := range []string{"a.txt", "a (1).txt"} {
		path, err := h.Write("Fotos/2026", "a.txt", strings.NewReader("x"))
		if err != nil || filepath.Base(path) != want {
			t.Fatalf("Write #%d = %q, %v; want %q", i, path, err, want)
		}
	}
	if err := os.Symlink(outside, filepath.Join(root, "fuga")); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Write("fuga", "b.txt", strings.NewReader("x")); err == nil {
		t.Fatal("escrita por ligacao simbolica para fora da raiz devia falhar")
	}
	if _, err := h.Create("fuga/sub"); err == nil {
		t.Fatal("criar pasta por ligacao simbolica para fora da raiz devia falhar")
	}
	folders, err := h.Folders()
	if err != nil || strings.Join(folders, ",") != "Fotos,Fotos/2026" {
		t.Fatalf("Folders = %v, %v", folders, err)
	}
	if _, err := h.Write("nao-existe", "c.txt", strings.NewReader("x")); err == nil {
		t.Fatal("pasta inexistente devia falhar")
	}
}

package blobstore

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestPutOpenDelete(t *testing.T) {
	s := New(t.TempDir())
	if err := s.Put("b", "2026/12/22/abc", strings.NewReader("conteudo")); err != nil {
		t.Fatal(err)
	}
	f, err := s.Open("b", "2026/12/22/abc")
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(f)
	f.Close()
	if string(got) != "conteudo" {
		t.Fatalf("lido %q", got)
	}
	if err := s.Delete("b", "2026/12/22/abc"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open("b", "2026/12/22/abc"); !os.IsNotExist(err) {
		t.Fatalf("objeto apagado devia faltar: %v", err)
	}
	if err := s.Delete("b", "2026/12/22/abc"); err != nil {
		t.Fatalf("apagar inexistente nao e erro: %v", err)
	}
}

func TestRejectsEscapingKeys(t *testing.T) {
	s := New(t.TempDir())
	for _, key := range []string{"../x", "a/../../x", ""} {
		if err := s.Put("b", key, strings.NewReader("x")); err == nil {
			t.Fatalf("chave %q devia ser recusada", key)
		}
	}
}

package hub

import (
	"errors"
	"testing"
	"time"
)

func TestRelayRegisterRejectsBadPaths(t *testing.T) {
	h := newTestHub()
	for _, p := range []string{"../x", "/etc/passwd", "a/../../b", "", "a\x00b"} {
		if _, err := h.Register("client-cccc", "pasta", "folder", []Entry{{Path: p, Size: 1}}); err == nil {
			t.Errorf("caminho %q devia ser recusado", p)
		}
	}
	if _, err := h.Register("client-cccc", "pasta", "folder", []Entry{{Path: "a/b", Size: 1}, {Path: "a/b", Size: 1}}); err == nil {
		t.Error("caminhos repetidos devem ser recusados")
	}
	if _, err := h.Register("client-cccc", "f", "file", []Entry{{Path: "f", Size: 1}, {Path: "g", Size: 1}}); err == nil {
		t.Error("um ficheiro so pode ter uma entrada")
	}
}

func newTestHub() *Hub {
	return &Hub{shares: map[string]*Share{}, tokens: map[string]string{}, clients: map[string]*relayClient{}, transfers: map[string]*Transfer{}, removed: map[string]time.Time{}}
}

func TestRelayRestoreKeepsLinkAcrossReloads(t *testing.T) {
	h := newTestHub()
	entries := []Entry{{Path: "a.txt", Size: 1}}
	orig, err := h.Register("tab-aaaa1111", "a.txt", "file", entries)
	if err != nil {
		t.Fatal(err)
	}
	// Recarregar a pagina: nova aba (outro clientId), mesma partilha, mesmo link.
	h.Attach("tab-aaaa1111")
	if _, err := h.RegisterRestore("tab-bbbb2222", orig.ID, orig.Token, "a.txt", "file", entries); !errors.Is(err, ErrClaimed) {
		t.Fatalf("com a aba antiga ligada devia dar errRelayClaimed, deu %v", err)
	}
	h.Detach("tab-aaaa1111", 1)
	back, err := h.RegisterRestore("tab-bbbb2222", orig.ID, orig.Token, "a.txt", "file", entries)
	if err != nil || back.Token != orig.Token || back.ID != orig.ID {
		t.Fatalf("restauro devia manter id e link: %+v %v", back, err)
	}
	// Depois de reiniciar o backend (hub vazio) o browser repoe a mesma partilha.
	fresh := newTestHub()
	again, err := fresh.RegisterRestore("tab-cccc3333", orig.ID, orig.Token, "a.txt", "file", entries)
	if err != nil || again.Token != orig.Token {
		t.Fatalf("restauro num hub vazio: %+v %v", again, err)
	}
	if _, err := fresh.RegisterRestore("tab-cccc3333", "zz", "yy", "a.txt", "file", entries); err == nil {
		t.Error("ids invalidos devem ser recusados")
	}
	// Retirada de proposito: nao ressuscita.
	fresh.Remove(orig.ID)
	if _, err := fresh.RegisterRestore("tab-cccc3333", orig.ID, orig.Token, "a.txt", "file", entries); !errors.Is(err, ErrGone) {
		t.Fatalf("partilha retirada devia dar errRelayGone, deu %v", err)
	}
}

package remote

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newAgent(t *testing.T) *Agent {
	return New(nil, t.TempDir(), func() {})
}

func TestConfigDropsWhatExpired(t *testing.T) {
	a := newAgent(t)
	a.nodes = parse([]json.RawMessage{
		[]byte(`{"id":"a","name":"A","key":"k","mode":"send"}`),
		[]byte(`{"id":"b","name":"B","expiresAt":"2026-01-01T10:00:00Z"}`),
		[]byte(`{"id":""}`), []byte(`3`),
	})
	line, any := a.config(time.Date(2026, 1, 1, 9, 59, 59, 0, time.UTC))
	if !any || !strings.Contains(string(line), `"id":"b"`) || !strings.Contains(string(line), `"key":"k"`) {
		t.Fatalf("faltam acordos válidos: %s", line)
	}
	// Sem falar com o Bindnet, a validade continua a contar.
	if line, any = a.config(time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)); !any || strings.Contains(string(line), `"id":"b"`) {
		t.Fatalf("o acordo expirado continua: %s", line)
	}
}

type pipe struct{ io.Writer }

func (pipe) Close() error { return nil }

func TestSendFollowsTheAgent(t *testing.T) {
	a := newAgent(t)
	if err := a.Send(context.Background(), "a", "/x", "x", nil); !errors.Is(err, ErrOffline) {
		t.Fatalf("sem agente: %v", err)
	}
	for _, c := range []struct {
		name, end, want string
	}{
		{"chegou", `{"transfer":{"id":"ID","sent":10,"done":true}}`, ""},
		{"recusado", `{"transfer":{"id":"ID","done":true,"error":"recusado"}}`, "O envio falhou: recusado."},
		{"sem ligação", `{"transfer":{"id":"ID","done":true,"offline":true,"error":"x"}}`, ErrOffline.Error()},
	} {
		reader, writer := io.Pipe()
		a.process = &process{input: pipe{writer}}
		go func() {
			var ask struct {
				Send struct{ ID, Node, Path string }
			}
			_ = json.NewDecoder(reader).Decode(&ask)
			for _, line := range []string{`{"transfer":{"id":"ID","sent":4}}`, c.end} {
				var e event
				_ = json.Unmarshal([]byte(strings.ReplaceAll(line, "ID", ask.Send.ID)), &e)
				a.handle(e)
			}
		}()
		var moved int64
		err := a.Send(context.Background(), "a", "/x", "x", func(n int64) { moved = n })
		if (err == nil) != (c.want == "") || (err != nil && err.Error() != c.want) || moved != 4 {
			t.Errorf("%s: %v, %d bytes", c.name, err, moved)
		}
	}
}

func TestReceivedFilesWaitForTheirOwner(t *testing.T) {
	a := newAgent(t)
	a.nodes = []node{{id: "n", name: "Casa"}}
	path := filepath.Join(a.Dir, "abc.ready")
	if err := os.WriteFile(path, []byte("dados"), 0o600); err != nil {
		t.Fatal(err)
	}
	var e event
	line, _ := json.Marshal(map[string]any{"received": map[string]any{"node": "n", "name": "foto.jpg", "path": path, "size": 5}})
	_ = json.Unmarshal(line, &e)
	a.handle(e)
	// Continua à espera depois de reabrir o programa.
	inbox := New(nil, a.Dir, func() {}).Inbox()
	if len(inbox) != 1 || inbox[0].Name != "foto.jpg" || inbox[0].PeerName != "Casa" || !Local(inbox[0].ID) {
		t.Fatalf("%+v", inbox)
	}
	if got, err := a.Take(inbox[0].ID); err != nil || got != path {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := a.Take(inbox[0].ID); err == nil || len(a.Inbox()) != 0 {
		t.Fatal("um ficheiro só se entrega uma vez")
	}
}

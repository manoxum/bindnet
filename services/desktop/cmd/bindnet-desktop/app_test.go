package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zalando/go-keyring"

	"bindnet/desktop/internal/instance"
)

// fakeBindnet responde como o painel e regista o que lhe foi pedido.
type fakeBindnet struct {
	mu       sync.Mutex
	calls    []string
	uploaded string
}

func (f *fakeBindnet) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	path := strings.TrimPrefix(r.URL.Path, "/api")
	f.mu.Lock()
	f.calls = append(f.calls, r.Method+" "+path+" "+string(body))
	f.mu.Unlock()
	if path == "/auth/login" {
		if !strings.Contains(string(body), `"certa"`) {
			http.Error(w, "utilizador ou senha invalidos", http.StatusUnauthorized)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "bindnet_session", Value: "sessao"})
		return
	}
	if cookie, err := r.Cookie("bindnet_session"); err != nil || cookie.Value != "sessao" {
		http.Error(w, "nao autenticado", http.StatusUnauthorized)
		return
	}
	answers := map[string]string{
		"/mesh/pairings": `[{"id":"a","status":"pending_in","peerName":"Escritório","peerFingerprint":"ff","offerEnabled":true},
			{"id":"b","status":"active","mobile":true,"peerName":"TCL"}]`,
		"/mesh/pairings/b/vpn":    `{"pairingId":"b","state":"requested","country":"PT"}`,
		"/mesh/ssh":               `{"peers":[],"requests":[{"id":7,"peerName":"Casa","state":"pending"},{"id":6,"peerName":"Casa","state":"expired"}]}`,
		"/remote-control":         `{"nodes":[{"id":"b","name":"TCL","state":"active","mode":"send"},{"id":"c","name":"Casa","state":"pending_in","mode":"receive","minutes":60,"screen":true}],"agent":null}`,
		"/files/inbox":            `[{"id":"i1","name":"../../fora.txt","peerName":"TCL","sizeBytes":5,"state":"pending"}]`,
		"/files/inbox/i1/accept":  `{"id":"g1"}`,
		"/files/item/g1/download": "dados",
		"/files/peers":            `[{"id":"b","name":"TCL","mobile":true}]`,
		"/files":                  `[]`,
	}
	if r.Method == http.MethodPost && (path == "/files" || path == "/files/peers/b/upload") {
		f.mu.Lock()
		f.uploaded = r.URL.Query().Get("name") + "=" + string(body)
		f.mu.Unlock()
		_, _ = w.Write([]byte(`{"shareToken":"tk"}`))
		return
	}
	if answer, found := answers[path]; found {
		_, _ = w.Write([]byte(answer))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (f *fakeBindnet) called(prefix string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, call := range f.calls {
		if strings.HasPrefix(call, prefix) {
			return true
		}
	}
	return false
}

func TestMain(m *testing.M) {
	keyring.MockInit()
	os.Exit(m.Run())
}

type harness struct {
	*testing.T
	app    *app
	server *fakeBindnet
	url    string
	client *http.Client
}

func start(t *testing.T) *harness {
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path=/nao/existe")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	fake := &fakeBindnet{}
	remote := httptest.NewServer(fake)
	t.Cleanup(remote.Close)
	a, err := newApp(t.TempDir(), "bindnet-teste-inexistente")
	if err != nil {
		t.Fatal(err)
	}
	a.config.Server = remote.URL
	go a.server.Serve()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go a.watch(ctx)
	jar, _ := cookiejar.New(nil)
	return &harness{t, a, fake, a.server.Descriptor().URL, &http.Client{Jar: jar}}
}

func (h *harness) open() {
	response, err := h.client.Get(h.app.server.LaunchURL())
	if err != nil || response.StatusCode != http.StatusOK {
		h.Fatalf("a janela não abriu: %v %v", response, err)
	}
	response.Body.Close()
}

func (h *harness) post(path string, body any) (int, string) {
	data, isText := body.(string)
	if !isText {
		encoded, _ := json.Marshal(body)
		data = string(encoded)
	}
	request, _ := http.NewRequest(http.MethodPost, h.url+path, bytes.NewReader([]byte(data)))
	request.Header.Set("X-Bindnet", "1")
	response, err := h.client.Do(request)
	if err != nil {
		h.Fatal(err)
	}
	defer response.Body.Close()
	text, _ := io.ReadAll(response.Body)
	return response.StatusCode, string(text)
}

func (h *harness) until(what string, done func() bool) {
	h.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if done() {
			return
		}
	}
	h.Fatalf("não aconteceu: %s", what)
}

func (h *harness) signIn() {
	h.open()
	if status, text := h.post("/api/do/login", map[string]string{"server": h.app.config.Server, "username": "admin", "password": "certa"}); status != 200 {
		h.Fatalf("entrada recusada: %s", text)
	}
	h.until("pronto", func() bool { return h.app.watcher.Snapshot().Status == "ready" })
}

func TestLoginAndRequests(t *testing.T) {
	h := start(t)
	h.open()
	if status, text := h.post("/api/do/login", map[string]string{"server": h.app.config.Server, "username": "admin", "password": "errada"}); status != 400 || !strings.Contains(text, "senha inválidos") {
		t.Fatalf("senha errada: %d %s", status, text)
	}
	h.signIn()
	snapshot := h.app.watcher.Snapshot()
	var kinds []string
	for _, request := range snapshot.Requests {
		kinds = append(kinds, request.Key())
	}
	if got := strings.Join(kinds, " "); got != "ssh:7 pairing:a vpn:b control:c" {
		t.Fatalf("pedidos: %s", got)
	}
	h.post("/api/do/decide", map[string]any{"kind": "ssh", "id": "7", "approve": true})
	h.post("/api/do/decide", map[string]any{"kind": "pairing", "id": "a"})
	h.post("/api/do/decide", map[string]any{"kind": "vpn", "id": "b"})
	h.post("/api/do/decide", map[string]any{"kind": "control", "id": "c", "approve": true})
	for _, call := range []string{`POST /remote-control/nodes/c/accept {"mode":"receive","minutes":60,"screen":true}`, `POST /mesh/ssh/requests/7/decision {"approve":true}`, "POST /mesh/pairings/a/end", `PUT /mesh/pairings/b/vpn {"allow":false,"policy":null}`} {
		if !h.server.called(call) {
			t.Errorf("faltou %s", call)
		}
	}
	if status, _ := h.post("/api/do/decide", map[string]any{"kind": "pairing", "id": "a", "approve": true}); status != 400 || h.server.called("POST /mesh/pairings/a/accept") {
		t.Error("um emparelhamento foi aceite sem termos")
	}
}

func TestFiles(t *testing.T) {
	h := start(t)
	h.signIn()
	if status, text := h.post("/api/send?name=nota.txt&peer=b&peerName=TCL", "olá"); status != 200 {
		t.Fatal(text)
	}
	h.until("envio", func() bool { items := h.app.queue.Items(); return len(items) == 1 && items[0].State == "done" })
	if h.server.uploaded != "nota.txt=olá" {
		t.Fatalf("enviado: %s", h.server.uploaded)
	}
	h.post("/api/do/accept-file", map[string]any{"file": h.app.watcher.Snapshot().Inbox[0]})
	h.until("descarga", func() bool { return h.app.queue.Items()[0].State == "done" })
	path := h.app.queue.Items()[0].Path
	if data, err := os.ReadFile(path); err != nil || string(data) != "dados" || filepath.Dir(path) != h.app.queue.Folder() || filepath.Base(path) != "fora.txt" {
		t.Fatalf("guardado em %s: %q %v", path, data, err)
	}
	if status, _ := h.post("/api/send?name=vazio", ""); status != 400 {
		t.Error("um ficheiro vazio foi aceite")
	}
}

func TestWindowIsPrivate(t *testing.T) {
	h := start(t)
	stranger := &http.Client{}
	if response, _ := stranger.Get(h.url + "/api/events"); response.StatusCode != http.StatusForbidden {
		t.Errorf("sem sessão: %d", response.StatusCode)
	}
	link := h.app.server.LaunchURL()
	if response, _ := h.client.Get(link); response.StatusCode != http.StatusOK {
		t.Fatalf("abrir: %d", response.StatusCode)
	}
	if response, _ := stranger.Get(link); response.StatusCode != http.StatusForbidden {
		t.Errorf("endereço reutilizado: %d", response.StatusCode)
	}
	// Outra página do navegador teria o cookie, mas não o cabeçalho.
	if response, _ := h.client.Post(h.url+"/api/do/quit", "text/plain", nil); response.StatusCode != http.StatusForbidden {
		t.Errorf("sem cabeçalho: %d", response.StatusCode)
	}
	request, _ := http.NewRequest(http.MethodGet, h.url+"/", nil)
	request.Host = "site.exemplo"
	if response, _ := h.client.Do(request); response.StatusCode != http.StatusForbidden {
		t.Errorf("outro nome: %d", response.StatusCode)
	}
}

func TestSecondInstanceUsesTheFirst(t *testing.T) {
	h := start(t)
	dir := t.TempDir()
	first, err := instance.Acquire(dir)
	if err != nil || first == nil {
		t.Fatal(err)
	}
	defer first.Close()
	if second, err := instance.Acquire(dir); err != nil || second != nil {
		t.Fatalf("duas instâncias: %v %v", second, err)
	}
	if err := first.Publish(h.app.server.Descriptor()); err != nil {
		t.Fatal(err)
	}
	if err := instance.Ask(dir, "outra"); err == nil {
		t.Error("uma ação desconhecida foi aceite")
	}
}

package files

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// owner simula a aba dona: serve cada pedido "pull" com blocos de 1000 bytes.
func owner(t *testing.T, svc *Service, clientID string, contents map[int][]byte) {
	t.Helper()
	ch, _ := svc.relay.Attach(clientID)
	go func() {
		for ev := range ch {
			data := contents[ev.Entry]
			tr := svc.relay.transfer(ev.Transfer)
			go func() {
				for off := ev.Start; off < ev.End; off += 1000 {
					end := min(off+1000, ev.End)
					if err := svc.relay.push(context.Background(), tr, off, data[off:end]); err != nil {
						return
					}
				}
			}()
		}
	}()
}

func relayServer(svc *Service) *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/files/r/{token}", relayLink(svc, false))
	mux.HandleFunc("GET /api/files/r/{token}/{name...}", relayLink(svc, false))
	return httptest.NewServer(mux)
}

func get(t *testing.T, url, rng string) (*http.Response, []byte) {
	t.Helper()
	req, _ := http.NewRequest("GET", url, nil)
	if rng != "" {
		req.Header.Set("Range", rng)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp, body
}

func TestRelayFileStreamsFromOwner(t *testing.T) {
	svc := &Service{relay: newTestHub()}
	data := bytes.Repeat([]byte("abcdefghij"), 450) // 4500 bytes, 5 blocos
	share, err := svc.relay.Register("client-aaaa", "dados.bin", "file", []relayEntry{{Path: "dados.bin", Size: int64(len(data))}})
	if err != nil {
		t.Fatal(err)
	}
	srv := relayServer(svc)
	defer srv.Close()
	url := srv.URL + "/api/files/r/" + share.Token

	if resp, _ := get(t, url, ""); resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("sem aba ligada devia dar 503, deu %d", resp.StatusCode)
	}
	owner(t, svc, "client-aaaa", map[int][]byte{0: data})

	resp, body := get(t, url, "")
	if resp.StatusCode != 200 || !bytes.Equal(body, data) {
		t.Fatalf("descarga completa falhou: %d, %d bytes", resp.StatusCode, len(body))
	}
	resp, body = get(t, url, "bytes=1500-2499")
	if resp.StatusCode != http.StatusPartialContent || !bytes.Equal(body, data[1500:2500]) {
		t.Fatalf("range falhou: %d, %d bytes", resp.StatusCode, len(body))
	}
	if got := svc.relay.List()[0].Downloads; got != 1 {
		t.Fatalf("so a descarga completa conta, downloads = %d", got)
	}
	svc.relay.Remove(share.ID)
	if resp, _ := get(t, url, ""); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("partilha removida devia dar 404, deu %d", resp.StatusCode)
	}
}

func TestRelayFolderZip(t *testing.T) {
	svc := &Service{relay: newTestHub()}
	a, b := bytes.Repeat([]byte("a"), 2500), []byte("ola")
	share, err := svc.relay.Register("client-bbbb", "fotos", "folder", []relayEntry{{Path: "fotos/a.txt", Size: 2500}, {Path: "fotos/sub/b.txt", Size: 3}, {Path: "fotos/vazio.txt", Size: 0}})
	if err != nil {
		t.Fatal(err)
	}
	owner(t, svc, "client-bbbb", map[int][]byte{0: a, 1: b})
	srv := relayServer(svc)
	defer srv.Close()
	resp, body := get(t, srv.URL+"/api/files/r/"+share.Token+"?download=1", "")
	if resp.StatusCode != 200 {
		t.Fatalf("zip: %d", resp.StatusCode)
	}
	zr, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil || len(zr.File) != 3 {
		t.Fatalf("zip invalido: %v (%d entradas)", err, len(zr.File))
	}
	rc, _ := zr.File[1].Open()
	got, _ := io.ReadAll(rc)
	if zr.File[1].Name != "fotos/sub/b.txt" || !bytes.Equal(got, b) {
		t.Fatalf("entrada 1 errada: %q %q", zr.File[1].Name, got)
	}
}

func TestRelayRegisterRejectsBadPaths(t *testing.T) {
	h := newTestHub()
	for _, p := range []string{"../x", "/etc/passwd", "a/../../b", "", "a\x00b"} {
		if _, err := h.Register("client-cccc", "pasta", "folder", []relayEntry{{Path: p, Size: 1}}); err == nil {
			t.Errorf("caminho %q devia ser recusado", p)
		}
	}
	if _, err := h.Register("client-cccc", "pasta", "folder", []relayEntry{{Path: "a/b", Size: 1}, {Path: "a/b", Size: 1}}); err == nil {
		t.Error("caminhos repetidos devem ser recusados")
	}
	if _, err := h.Register("client-cccc", "f", "file", []relayEntry{{Path: "f", Size: 1}, {Path: "g", Size: 1}}); err == nil {
		t.Error("um ficheiro so pode ter uma entrada")
	}
}

func TestParseRange(t *testing.T) {
	cases := []struct {
		in         string
		start, end int64
		partial    bool
	}{
		{"", 0, 100, false}, {"bytes=10-", 10, 100, true}, {"bytes=10-19", 10, 20, true},
		{"bytes=-5", 95, 100, true}, {"bytes=200-", 0, 100, false}, {"bytes=0-1,5-6", 0, 100, false}, {"bytes=50-900", 50, 100, true},
	}
	for _, c := range cases {
		s, e, p := parseRange(c.in, 100)
		if s != c.start || e != c.end || p != c.partial {
			t.Errorf("parseRange(%q) = %d,%d,%v", c.in, s, e, p)
		}
	}
}

func newTestService() *Service {
	return &Service{relay: newTestHub()}
}

func TestRelayViewModeIsInlineAndSafe(t *testing.T) {
	svc := newTestService()
	data := []byte("<script>alert(1)</script>")
	share, _ := svc.relay.Register("client-dddd", "nota.html", "file", []relayEntry{{Path: "nota.html", Size: int64(len(data))}})
	owner(t, svc, "client-dddd", map[int][]byte{0: data})
	srv := relayServer(svc)
	defer srv.Close()
	resp, body := get(t, srv.URL+"/api/files/r/"+share.Token+"?view=1", "")
	if resp.StatusCode != 200 || !bytes.Equal(body, data) {
		t.Fatalf("view: %d %q", resp.StatusCode, body)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/plain; charset=utf-8" {
		t.Errorf("html tem de ser mostrado como texto, Content-Type = %q", ct)
	}
	if cd := resp.Header.Get("Content-Disposition"); !strings.HasPrefix(cd, "inline") {
		t.Errorf("Content-Disposition = %q", cd)
	}
	if !strings.Contains(resp.Header.Get("Content-Security-Policy"), "sandbox") {
		t.Error("falta a CSP com sandbox na pre-visualizacao")
	}
	if got := svc.relay.List()[0].Downloads; got != 0 {
		t.Errorf("a pre-visualizacao nao conta como download, downloads = %d", got)
	}
	bin, _ := svc.relay.Register("client-dddd", "dados.bin", "file", []relayEntry{{Path: "dados.bin", Size: 3}})
	if resp, _ := get(t, srv.URL+"/api/files/r/"+bin.Token+"?view=1", ""); resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Errorf("sem pre-visualizacao devia dar 415, deu %d", resp.StatusCode)
	}
}

func TestRelayPublicLinkOnlyWhenEnabled(t *testing.T) {
	svc := newTestService()
	share, _ := svc.relay.Register("client-eeee", "a.txt", "file", []relayEntry{{Path: "a.txt", Size: 1}})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/files/pub/r/{token}", relayLink(svc, true))
	srv := httptest.NewServer(mux)
	defer srv.Close()
	if resp, _ := get(t, srv.URL+"/api/files/pub/r/"+share.Token, ""); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("nao publica devia dar 404, deu %d", resp.StatusCode)
	}
	svc.relay.SetPublic(share.ID, true)
	if resp, _ := get(t, srv.URL+"/api/files/pub/r/"+share.Token, ""); resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("publica mas sem aba ligada devia dar 503, deu %d", resp.StatusCode)
	}
}

func TestViewerPageRenders(t *testing.T) {
	rec := httptest.NewRecorder()
	serveRelayPage(rec, &RelayShare{Name: "fotos", Kind: "folder", Items: 1, SizeBytes: 10, Entries: []relayEntry{{Path: "fotos/<img>.png", Size: 10}}})
	body := rec.Body.String()
	if rec.Code != 200 || !strings.Contains(body, `id="view"`) || strings.Contains(body, "<img>.png") {
		t.Fatalf("pagina invalida (%d); o nome tem de vir escapado", rec.Code)
	}
}

func TestPreviewKind(t *testing.T) {
	for name, want := range map[string]string{"a.PNG": "image", "v.mp4": "video", "s.mp3": "audio", "d.pdf": "pdf", "n.json": "text", "x.exe": "", "semext": ""} {
		if got := previewKind(name); got != want {
			t.Errorf("previewKind(%q) = %q, want %q", name, got, want)
		}
	}
}

func newTestHub() *Hub {
	return &Hub{shares: map[string]*RelayShare{}, tokens: map[string]string{}, clients: map[string]*relayClient{}, transfers: map[string]*relayTransfer{}, removed: map[string]time.Time{}}
}

func TestRelayRestoreKeepsLinkAcrossReloads(t *testing.T) {
	h := newTestHub()
	entries := []relayEntry{{Path: "a.txt", Size: 1}}
	orig, err := h.Register("tab-aaaa1111", "a.txt", "file", entries)
	if err != nil {
		t.Fatal(err)
	}
	// Recarregar a pagina: nova aba (outro clientId), mesma partilha, mesmo link.
	h.Attach("tab-aaaa1111")
	if _, err := h.RegisterRestore("tab-bbbb2222", orig.ID, orig.Token, "a.txt", "file", entries); !errors.Is(err, errRelayClaimed) {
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
	if _, err := fresh.RegisterRestore("tab-cccc3333", orig.ID, orig.Token, "a.txt", "file", entries); !errors.Is(err, errRelayGone) {
		t.Fatalf("partilha retirada devia dar errRelayGone, deu %v", err)
	}
}

// O ecra cheio (.lb) usa display:flex e anulava o atributo hidden: a pagina do
// link ficava coberta por uma camada desfocada e nao listava nada.
func TestViewerCSSKeepsHiddenElementsHidden(t *testing.T) {
	if !strings.Contains(string(viewerCSS), "[hidden]{display:none!important}") {
		t.Fatal("o CSS da pagina do link tem de esconder os elementos com o atributo hidden")
	}
}

func TestRelayDownloadKeepsOriginalNameAndType(t *testing.T) {
	svc := &Service{relay: newTestHub()}
	data := []byte("conteudo do dump")
	share, err := svc.relay.Register("client-dddd", "pasta", "folder", []relayEntry{{Path: "pasta/dump/cc24.dump", Size: int64(len(data))}, {Path: "pasta/Relatório final.pdf", Size: int64(len(data))}})
	if err != nil {
		t.Fatal(err)
	}
	owner(t, svc, "client-dddd", map[int][]byte{0: data, 1: data})
	srv := relayServer(svc)
	defer srv.Close()
	// O nome no caminho (cc24.dump) nao muda o que e servido: o ficheiro vem do ?f=.
	for query, want := range map[string]string{"/cc24.dump?f=0&download=1": "cc24.dump", "/Relat%C3%B3rio%20final.pdf?f=1&download=1": "Relatório final.pdf", "?f=0&download=1": "cc24.dump"} {
		resp, _ := get(t, srv.URL+"/api/files/r/"+share.Token+query, "")
		_, params, err := mime.ParseMediaType(resp.Header.Get("Content-Disposition"))
		if err != nil || params["filename"] != want || !strings.HasPrefix(resp.Header.Get("Content-Disposition"), "attachment") {
			t.Errorf("%s: Content-Disposition = %q, queria o nome %q", query, resp.Header.Get("Content-Disposition"), want)
		}
	}
}

func TestRelayRoutesHaveNoConflicts(t *testing.T) {
	mux := http.NewServeMux()
	registerRelayRoutes(mux, func(h http.HandlerFunc) http.HandlerFunc { return h }, newTestService(), nil, nil)
}

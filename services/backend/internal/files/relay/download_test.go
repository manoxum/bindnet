package relay

import (
	"archive/zip"
	"bytes"
	"io"
	"mime"
	"net/http"
	"strings"
	"testing"

	"bindnet/backend/internal/files/relay/hub"
)

func TestRelayFileStreamsFromOwner(t *testing.T) {
	svc := newTestService()
	data := bytes.Repeat([]byte("abcdefghij"), 450) // 4500 bytes, 5 blocos
	share, err := svc.relay.Register("client-aaaa", "dados.bin", "file", []hub.Entry{{Path: "dados.bin", Size: int64(len(data))}})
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
	svc := newTestService()
	a, b := bytes.Repeat([]byte("a"), 2500), []byte("ola")
	share, err := svc.relay.Register("client-bbbb", "fotos", "folder", []hub.Entry{{Path: "fotos/a.txt", Size: 2500}, {Path: "fotos/sub/b.txt", Size: 3}, {Path: "fotos/vazio.txt", Size: 0}})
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

func TestRelayDownloadKeepsOriginalNameAndType(t *testing.T) {
	svc := newTestService()
	data := []byte("conteudo do dump")
	share, err := svc.relay.Register("client-dddd", "pasta", "folder", []hub.Entry{{Path: "pasta/dump/cc24.dump", Size: int64(len(data))}, {Path: "pasta/Relatório final.pdf", Size: int64(len(data))}})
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

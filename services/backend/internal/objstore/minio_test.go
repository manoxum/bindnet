package objstore

import (
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

// Integracao contra um MinIO real (OBJSTORE_TEST_ENDPOINT, _USER, _PASSWORD):
// bucket, PUT com Content-Type e UNSIGNED-PAYLOAD, GET e DELETE.
func TestAgainstRealMinIO(t *testing.T) {
	endpoint := os.Getenv("OBJSTORE_TEST_ENDPOINT")
	if endpoint == "" {
		t.Skip("OBJSTORE_TEST_ENDPOINT nao definido")
	}
	c := NewClient(endpoint, os.Getenv("OBJSTORE_TEST_USER"), os.Getenv("OBJSTORE_TEST_PASSWORD"))
	ctx := context.Background()
	for i := 0; i < 2; i++ { // a segunda criacao (409) nao e erro
		resp, err := c.Do(ctx, http.MethodPut, "bindnet-backups", "", nil, 0, "")
		if err != nil {
			t.Fatalf("criar bucket (%d): %v", i, err)
		}
		resp.Body.Close()
	}
	body := "conteudo de teste"
	key := "2026/12/22/abc123"
	resp, err := c.Do(ctx, http.MethodPut, "bindnet-backups", key, strings.NewReader(body), int64(len(body)), "text/plain")
	if err != nil {
		t.Fatalf("PUT: %v", err)
	}
	resp.Body.Close()
	resp, err = c.Do(ctx, http.MethodGet, "bindnet-backups", key, nil, 0, "")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	got, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(got) != body || resp.Header.Get("Content-Type") != "text/plain" {
		t.Fatalf("GET = %q (%s)", got, resp.Header.Get("Content-Type"))
	}
	resp, err = c.Do(ctx, http.MethodDelete, "bindnet-backups", key, nil, 0, "")
	if err != nil {
		t.Fatalf("DELETE: %v", err)
	}
	resp.Body.Close()
	if _, err := c.Do(ctx, http.MethodGet, "bindnet-backups", key, nil, 0, ""); err == nil {
		t.Fatal("objeto apagado nao devia existir")
	}
	bad := NewClient(endpoint, os.Getenv("OBJSTORE_TEST_USER"), "senha-errada")
	if _, err := bad.Do(ctx, http.MethodGet, "bindnet-backups", "x", nil, 0, ""); err == nil {
		t.Fatal("credenciais erradas devem falhar")
	}
}

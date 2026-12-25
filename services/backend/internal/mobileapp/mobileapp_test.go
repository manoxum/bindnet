package mobileapp

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"bindnet/backend/internal/pairing"
)

type fakeNode struct{ invite pairing.Invite }

func (f fakeNode) Invite(context.Context) (pairing.Invite, error) { return f.invite, nil }

func TestInfoAndDownload(t *testing.T) {
	dir := t.TempDir()
	s := &service{dir: dir, nodes: fakeNode{pairing.Invite{Gateway: "https://g.example/", Channels: []string{"192.168.1.5:8531", "[fd00::1]:8531"}}}}
	if info, err := s.info(context.Background()); err != nil || info.Available {
		t.Fatalf("sem APK = %+v, %v", info, err)
	}
	missing := httptest.NewRecorder()
	s.download(missing, httptest.NewRequest("GET", routePath, nil))
	if missing.Code != 404 {
		t.Fatalf("descarga sem APK = %d", missing.Code)
	}
	if err := os.WriteFile(filepath.Join(dir, fileName), []byte("conteudo"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "version"), []byte("1.2.3.4\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	info, err := s.info(context.Background())
	if err != nil || !info.Available || info.Size != 8 || info.Version != "1.2.3.4" {
		t.Fatalf("info = %+v, %v", info, err)
	}
	want := []string{"https://g.example/_bindnet/app/bindnet.apk", "http://192.168.1.5/_bindnet/app/bindnet.apk", portalURL}
	if len(info.Channels) != len(want) {
		t.Fatalf("canais = %+v", info.Channels)
	}
	for i, url := range want {
		if info.Channels[i].URL != url {
			t.Errorf("canal %d = %s", i, info.Channels[i].URL)
		}
	}
	request := httptest.NewRequest("GET", routePath, nil)
	request.Header.Set("Range", "bytes=2-4")
	partial := httptest.NewRecorder()
	s.download(partial, request)
	if partial.Code != 206 || partial.Body.String() != "nte" || partial.Header().Get("Content-Type") != "application/vnd.android.package-archive" {
		t.Fatalf("retoma = %d %q", partial.Code, partial.Body.String())
	}
}

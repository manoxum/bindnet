package relay

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bindnet/backend/internal/files/relay/hub"
)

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

func TestRelayViewModeIsInlineAndSafe(t *testing.T) {
	svc := newTestService()
	data := []byte("<script>alert(1)</script>")
	share, _ := svc.relay.Register("client-dddd", "nota.html", "file", []hub.Entry{{Path: "nota.html", Size: int64(len(data))}})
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
	bin, _ := svc.relay.Register("client-dddd", "dados.bin", "file", []hub.Entry{{Path: "dados.bin", Size: 3}})
	if resp, _ := get(t, srv.URL+"/api/files/r/"+bin.Token+"?view=1", ""); resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Errorf("sem pre-visualizacao devia dar 415, deu %d", resp.StatusCode)
	}
}

func TestRelayPublicLinkOnlyWhenEnabled(t *testing.T) {
	svc := newTestService()
	share, _ := svc.relay.Register("client-eeee", "a.txt", "file", []hub.Entry{{Path: "a.txt", Size: 1}})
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

func TestRelayRoutesHaveNoConflicts(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, func(h http.HandlerFunc) http.HandlerFunc { return h }, newTestService(), nil, nil)
}

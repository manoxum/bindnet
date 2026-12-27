package vpn

import (
	"bindnet/vpn-egress/internal/catalog"
	"bindnet/vpn-egress/internal/profiles"
	"bindnet/vpn-egress/internal/selection"
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type gate struct {
	policy           selection.Policy
	calls, rotations int
	client           *http.Client
	dial             func(context.Context, selection.Policy, string) (net.Conn, error)
}

func (g *gate) ClientFor(p selection.Policy) *http.Client { g.policy = p; g.calls++; return g.client }
func (g *gate) Status() map[string]any                    { return map[string]any{"generation": uint64(1)} }
func (g *gate) Rotate(string)                             { g.rotations++ }
func (g *gate) DialFor(ctx context.Context, p selection.Policy, target string) (net.Conn, error) {
	g.policy = p
	return g.dial(ctx, p, target)
}
func call(h *Handler, method, path string, data any) *httptest.ResponseRecorder {
	body, _ := json.Marshal(data)
	r := httptest.NewRequest(method, path, strings.NewReader(string(body)))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func TestGeneralRequestsKeepBinaryCookiesPolicyAndRawResponse(t *testing.T) {
	g := &gate{}
	g.client = &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		data, _ := io.ReadAll(r.Body)
		if string(data) != "\x00\xffform" || r.Header.Get("Cookie") != "source=value" || r.Header.Get("Authorization") != "provider-token" {
			t.Fatal("body or source credentials changed", r.Header, data)
		}
		return &http.Response{StatusCode: 206, Header: http.Header{"Set-Cookie": {"one=1; HttpOnly", "two=2"}, "Content-Type": {"video/mp4"}, "Content-Length": {"3"}}, Body: io.NopCloser(strings.NewReader("123"))}, nil
	})}
	h := New(g, profiles.New(t.TempDir()))
	w := call(h, "POST", "/vpn/request", input{Method: "POST", URL: "https://example.org/video", ExtensionKey: "extension", Policy: selection.Policy{Mode: "countries", Countries: []string{"jp", "us"}}, Headers: map[string]string{"Cookie": "source=value", "Authorization": "provider-token"}, BodyBase64: base64.StdEncoding.EncodeToString([]byte("\x00\xffform"))})
	if w.Code != 206 || w.Body.String() != "123" || len(w.Header().Values("Set-Cookie")) != 2 || w.Header().Get("Content-Length") != "3" || len(g.policy.Countries) != 2 {
		t.Fatal("raw VPN response or policy changed", w.Code, w.Body.String(), g.policy)
	}
}
func TestGeneralRoutesNeverPermitDirectPrivateOrUnapprovedPorts(t *testing.T) {
	g := &gate{}
	h := New(g, profiles.New(t.TempDir()))
	for _, target := range []string{"https://127.0.0.1/a", "http://10.0.0.1/", "https://user:pass@example.org/", "https://example.org:444/", "http://localhost/", "https://example.org/a#secret", "http://[::1]/"} {
		w := call(h, "POST", "/vpn/request", input{Method: "GET", URL: target, ExtensionKey: "extension", Policy: selection.Policy{Mode: "automatic"}})
		if w.Code != 422 {
			t.Fatal("unsafe target accepted", target, w.Code)
		}
	}
	w := call(h, "POST", "/vpn/request", input{Method: "GET", URL: "https://example.org", ExtensionKey: "extension", Policy: selection.Policy{Mode: "direct"}})
	if w.Code != 422 || g.calls != 0 {
		t.Fatal("direct policy bypassed verified VPN")
	}
	for _, raw := range []string{"http://example.org/path", "https://example.org/path", "http://example.org:80/path"} {
		if _, err := target(raw); err != nil {
			t.Fatal("public standard-port source refused", raw)
		}
	}
}

func TestGatewayPreservesSourceProtocolWithoutInterpretingIt(t *testing.T) {
	encoded := []byte{0x1f, 0x8b, 0xff, 0x01}
	g := &gate{client: &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Request-Time") != "source-owned" || r.Header.Get("Accept-Encoding") != "gzip, deflate" {
			t.Error("VPN transport rewrote source protocol headers")
		}
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}, "Content-Encoding": {"gzip"}, "X-VPN-Generation": {"7"}}, Body: io.NopCloser(strings.NewReader(string(encoded)))}, nil
	})}}
	w := call(New(g, nil), "POST", "/vpn/request", input{Method: "GET", URL: "https://independent-source.example/catalog", ExtensionKey: "unrelated-extension", Policy: selection.Policy{Mode: "automatic"}, Headers: map[string]string{"Request-Time": "source-owned", "Accept-Encoding": "gzip, deflate"}})
	if w.Code != 200 || w.Body.String() != string(encoded) || w.Header().Get("Content-Encoding") != "gzip" || w.Header().Get("X-VPN-Generation") != "7" {
		t.Fatal("VPN transport decoded or changed provider bytes", w.Code, w.Header())
	}
}

// catalogGate e um dono dos tuneis que so conhece os servidores do catalogo.
type catalogGate struct {
	gate
	store *catalog.Store
}

func (g *catalogGate) ServerExists(id string) bool { return g.store.ServerExists(id, g.Status()) }

func TestExplicitServerPolicyRequiresAvailableCatalogCandidate(t *testing.T) {
	root := t.TempDir()
	pool := vpngate.Pool{UpdatedAt: time.Now(), Records: []vpngate.Record{{Server: vpngate.Server{ID: "relay", IP: "8.8.8.8"}}}}
	if err := pool.Save(filepath.Join(root, "pool.json")); err != nil {
		t.Fatal(err)
	}
	g := &catalogGate{store: catalog.New(root)}
	h := New(g, nil)
	if _, err := h.policy(selection.Policy{Mode: "server", ServerID: "relay"}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.policy(selection.Policy{Mode: "server", ServerID: "unknown"}); err == nil {
		t.Fatal("unknown explicit server accepted")
	}
	if _, err := g.store.SetProvider("vpngate", false); err != nil {
		t.Fatal(err)
	}
	if _, err := h.policy(selection.Policy{Mode: "server", ServerID: "relay"}); err == nil {
		t.Fatal("disabled provider accepted for new selection")
	}
}

package broker

import (
	"bindnet/vpn-egress/internal/selection"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fixtureGate struct{}

func (fixtureGate) ClientFor(selection.Policy) *http.Client { panic("unexpected origin access") }
func (fixtureGate) Status() map[string]any                  { return map[string]any{"ready": false} }

func TestOnlyGenericVPNRoutesAreAuthenticatedAndSourceIndependent(t *testing.T) {
	handler := New(fixtureGate{}, "fixture-secret")
	for _, path := range []string{"/status", "/vpn/status", "/vpn/profiles", "/vpn/request", "/vpn/connect"} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 401 || w.Header().Get("X-VPN-Egress-Error") != "auth" {
			t.Fatal(path, w.Code)
		}
	}
	for _, path := range []string{"/status", "/vpn/status"} {
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("Authorization", "Bearer fixture-secret")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"ready":false`) {
			t.Fatal(path, w.Code)
		}
	}
	for _, path := range []string{"/resource", "/request"} {
		r := httptest.NewRequest("GET", path, nil)
		r.Header.Set("Authorization", "Bearer fixture-secret")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != 404 {
			t.Fatal("legacy source route retained", path, w.Code)
		}
	}
}

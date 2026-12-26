package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bindnet/vpn-snx/internal/link"
)

type fake struct{ last string }

func (f *fake) Status() link.Status            { return link.Status{State: link.StateOff} }
func (f *fake) Configure(a, u, p string) error { f.last = a + "|" + u + "|" + p; return nil }
func (f *fake) Enable(on bool) error           { return errors.New("configure primeiro") }
func (f *fake) Trust(fingerprint string) error { f.last = fingerprint; return nil }
func (f *fake) Forget() error                  { f.last = "esquecido"; return nil }

func TestAPI(t *testing.T) {
	snx := &fake{}
	handler := New("0123456789012345678901234", snx)
	for _, c := range []struct {
		method, path, token, body string
		status                    int
		last                      string
	}{
		{"GET", "/health", "", "", 200, ""},
		{"GET", "/snx", "", "", 401, ""},
		{"GET", "/snx", "0123456789012345678901234", "", 200, ""},
		{"PUT", "/snx", "0123456789012345678901234", `{"server":"g","username":"u","password":"p"}`, 204, "g|u|p"},
		{"POST", "/snx/connect", "0123456789012345678901234", "", 400, "g|u|p"},
		{"POST", "/snx/trust", "0123456789012345678901234", `{"fingerprint":"AA"}`, 204, "AA"},
		{"DELETE", "/snx", "0123456789012345678901234", "", 204, "esquecido"},
	} {
		request := httptest.NewRequest(c.method, c.path, strings.NewReader(c.body))
		request.Header.Set("Authorization", "Bearer "+c.token)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != c.status || snx.last != c.last {
			t.Errorf("%s %s: %d %q (%s)", c.method, c.path, response.Code, snx.last, response.Body)
		}
	}
	if New("", snx) == nil || http.StatusOK != 200 {
		t.Fatal()
	}
}

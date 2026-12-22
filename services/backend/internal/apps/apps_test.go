package apps

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPickZone(t *testing.T) {
	cases := map[string]string{
		"local.com,local,test,example": "local.com",
		"local,test,local.com":         "local.com",
		"local,corp.lan":               "corp.lan",
		"local,test":                   "local",
		"":                             "local.com",
		"*.dev.lan":                    "dev.lan",
	}
	for raw, want := range cases {
		if got := pickZone(raw); got != want {
			t.Fatalf("pickZone(%q) = %q, esperava %q", raw, got, want)
		}
	}
}

func TestPickInstancePrefersRunning(t *testing.T) {
	scanned := []Scanned{{App: "kaxafirme", Container: "a"}, {App: "kaxafirme", Container: "b", Running: true}, {App: "x", Running: true}}
	got, ok := pickInstance(scanned, "kaxafirme")
	if !ok || got.Container != "b" {
		t.Fatalf("instancia inesperada: %+v", got)
	}
	if _, ok := pickInstance(scanned, "nada"); ok {
		t.Fatal("aplicacao inexistente encontrada")
	}
}

func TestSiteContent(t *testing.T) {
	content := siteContent("kaxafirme", "kaxafirme.local.com", "kxf-frontend-1", "80")
	for _, want := range []string{"# bindnet-app: kaxafirme\n", "server_name kaxafirme.local.com;", "set $app_upstream http://kxf-frontend-1:80;", "/etc/nginx/ssl/kaxafirme.local.com/server.crt"} {
		if !strings.Contains(content, want) {
			t.Fatalf("site sem %q:\n%s", want, content)
		}
	}
}

func TestReplacedSitesColumn(t *testing.T) {
	if got := splitNames(joinNames([]string{"kaxafirma.local.com", "outro"})); len(got) != 2 || got[0] != "kaxafirma.local.com" || got[1] != "outro" {
		t.Fatalf("ida e volta inesperada: %v", got)
	}
	if got := splitNames(""); len(got) != 0 {
		t.Fatalf("coluna vazia devia dar lista vazia: %v", got)
	}
	if got := mergeNames([]string{"a", "b"}, []string{"b", "c"}); strings.Join(got, ",") != "a,b,c" {
		t.Fatalf("junção inesperada: %v", got)
	}
}

func TestConflictResponse(t *testing.T) {
	err := fmt.Errorf("integrar: %w", &ConflictError{Domain: "kaxafirme.local.com",
		Sites: []ConflictSite{{Name: "kaxafirma.local.com", ServerNames: []string{"*.kaxafirme.local.com", "kaxafirme.local.com"}}}})
	if !errors.Is(err, ErrConflict) {
		t.Fatal("ConflictError devia ser um ErrConflict")
	}
	recorder := httptest.NewRecorder()
	writeError(recorder, err)
	var body struct {
		Domain string         `json:"domain"`
		Sites  []ConflictSite `json:"sites"`
	}
	if recorder.Code != http.StatusConflict || json.Unmarshal(recorder.Body.Bytes(), &body) != nil {
		t.Fatalf("resposta inesperada: %d %s", recorder.Code, recorder.Body.String())
	}
	if body.Domain != "kaxafirme.local.com" || len(body.Sites) != 1 || body.Sites[0].Name != "kaxafirma.local.com" {
		t.Fatalf("corpo inesperado: %+v", body)
	}
}

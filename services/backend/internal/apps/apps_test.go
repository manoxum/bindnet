package apps

import (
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

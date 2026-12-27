package edgesite

import (
	"strings"
	"testing"
)

func TestSiteContent(t *testing.T) {
	content := Content("kaxafirme", "kaxafirme.local.com", "kxf-frontend-1", "80")
	for _, want := range []string{"# bindnet-app: kaxafirme\n", "server_name kaxafirme.local.com;", "set $app_upstream http://kxf-frontend-1:80;", "/etc/nginx/ssl/kaxafirme.local.com/server.crt"} {
		if !strings.Contains(content, want) {
			t.Fatalf("site sem %q:\n%s", want, content)
		}
	}
}

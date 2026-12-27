package sitespec

import (
	"strings"
	"testing"
)

func TestRenderProfilesAndRedirect(t *testing.T) {
	s := validSpec()
	s.Routes = []Route{{Path: "/events", Profile: "sse"}, {Path: "/ws", Profile: "websocket"}, {Path: "/upload", Profile: "upload", BodySize: 512}}
	_ = s.Validate()
	out := Render(s, "kxf-clx123abc", "/etc/nginx/ssl/kxf-clx123abc/server.crt", "/etc/nginx/ssl/kxf-clx123abc/server.key")
	for _, want := range []string{
		"# bindnet-integration-site:kxf-clx123abc", "return 308 https://$host$request_uri;", "listen 443 ssl;",
		"location /events {", "proxy_buffering off;", "location /ws {", "proxy_set_header Upgrade $http_upgrade;",
		"proxy_request_buffering off;", "client_max_body_size 512m;", "location / {", "set $upstream_app http://loja-app:3000;",
		"server_name app.loja.local.com;",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("falta %q em:\n%s", want, out)
		}
	}
	if strings.Count(out, "{") != strings.Count(out, "}") {
		t.Fatal("chavetas desequilibradas")
	}
}

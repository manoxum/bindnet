package sites

import (
	"strings"
	"testing"
)

func TestRenderPicksUpstreamByOriginTLS(t *testing.T) {
	tls := Render("tomatos.xcosta.bnet.com", "api.tomatos.local.com", true, false)
	for _, want := range []string{
		"server_name tomatos.xcosta.bnet.com;",
		"proxy_pass https://127.0.0.1:443;",
		"set $exposure_host api.tomatos.local.com;",
		"proxy_ssl_name $exposure_host;",
		"proxy_set_header Host $exposure_host;",
		"ssl_certificate /etc/nginx/ssl/tomatos.xcosta.bnet.com/server.crt;",
	} {
		if !strings.Contains(tls, want) {
			t.Fatalf("config TLS sem %q:\n%s", want, tls)
		}
	}
	plain := Render("tomatos.xcosta.bnet.com", "api.tomatos.local.com", false, false)
	if !strings.Contains(plain, "proxy_pass http://127.0.0.1:80;") || strings.Contains(plain, "proxy_ssl_name") {
		t.Fatalf("config sem TLS na origem errada:\n%s", plain)
	}
}

func TestRenderWildcardMapsSubdomains(t *testing.T) {
	config := Render("flowcore.xcosta.bnet.com", "flowcore.local.com", true, true)
	for _, want := range []string{
		`server_name ~^(?<exposure_sub>(?:[a-z0-9-]+\.)*)flowcore\.xcosta\.bnet\.com$;`,
		`set $exposure_host "${exposure_sub}flowcore.local.com";`,
		`proxy_redirect ~*^https?://((?:[a-z0-9-]+\.)*)flowcore\.local\.com(/.*)?$ $scheme://$1flowcore.xcosta.bnet.com$2;`,
	} {
		if !strings.Contains(config, want) {
			t.Fatalf("config curinga sem %q:\n%s", want, config)
		}
	}
}

func TestRenderRewritesOriginAndRefererToOriginalName(t *testing.T) {
	for _, wildcard := range []bool{false, true} {
		config := Render("flowkey.ahmed.bnet.com", "flowkey.local.com", true, wildcard)
		for _, want := range []string{
			"proxy_set_header Origin $exposure_origin;",
			"proxy_set_header Referer $exposure_referer;",
			`set $exposure_origin "$1://$2flowkey.local.com";`,
			`set $exposure_referer "$1://$2flowkey.local.com$3";`,
		} {
			if !strings.Contains(config, want) {
				t.Fatalf("wildcard=%v: falta %q em:\n%s", wildcard, want, config)
			}
		}
	}
}

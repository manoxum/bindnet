package integrationsites

import (
	"fmt"
	"strings"
)

func orDefault(v, fallback int) int {
	if v == 0 {
		return fallback
	}
	return v
}

// Render gera o site com o mesmo comportamento do renderizador do
// KaxaFirme (rotas por perfil, timeouts, corpo maximo, websocket), mas so
// a partir de campos validados. certPath/keyPath vem do Bindnet.
func Render(s Spec, site, certPath, keyPath string) string {
	target := fmt.Sprintf("%s:%d", s.Alias, s.Port)
	websocket := s.Websocket == nil || *s.Websocket
	read, send := orDefault(s.ReadTimeout, 3600), orDefault(s.SendTimeout, 3600)
	connect := orDefault(s.ConnectTimeout, 10)
	upgrade := "    set $connection_upgrade close;\n    if ($http_upgrade != \"\") { set $connection_upgrade upgrade; }\n"

	routes := s.Routes
	hasRoot := false
	for _, r := range routes {
		hasRoot = hasRoot || (r.Path == "/" && r.Match == "prefix")
	}
	var proxy strings.Builder
	proxy.WriteString("    resolver 127.0.0.11 valid=10s ipv6=off;\n    resolver_timeout 5s;\n")
	fmt.Fprintf(&proxy, "    set $upstream_app http://%s;\n", target)
	usesUpgrade := websocket && len(routes) == 0
	for _, r := range routes {
		usesUpgrade = usesUpgrade || r.Profile == "websocket"
	}
	if usesUpgrade {
		proxy.WriteString(upgrade)
	}
	fmt.Fprintf(&proxy, "    client_max_body_size %dm;\n", orDefault(s.ClientMaxBodySize, 100))
	if len(routes) == 0 {
		route := Route{Path: "/", Match: "prefix", Profile: "http", ReadTimeout: read, SendTimeout: send}
		if websocket {
			route.Profile = "websocket-compatible"
		}
		proxy.WriteString(location(route, connect, read, send))
	} else {
		if !hasRoot {
			routes = append(routes, Route{Path: "/", Match: "prefix", Profile: "http"})
		}
		for _, r := range routes {
			proxy.WriteString(location(r, connect, read, send))
		}
	}

	names := fmt.Sprintf("    server_name %s;\n", strings.Join(s.Domains, " "))
	header := fmt.Sprintf("# bindnet-integration-site:%s\n# Gerido pelo Bindnet a pedido do KaxaFirme (publicação %s). Alterações manuais são substituídas.\n", site, s.Ref)
	httpBody := proxy.String()
	if s.SSL == "bindnet" && s.ForceHTTPS {
		httpBody = "    location / { return 308 https://$host$request_uri; }\n"
	}
	out := header + "server {\n    listen 80;\n    listen [::]:80;\n" + names + httpBody + "}\n"
	if s.SSL == "bindnet" {
		out += "\nserver {\n    listen 443 ssl;\n    listen [::]:443 ssl;\n" + names +
			fmt.Sprintf("    ssl_certificate %s;\n    ssl_certificate_key %s;\n    ssl_protocols TLSv1.2 TLSv1.3;\n", certPath, keyPath) +
			proxy.String() + "}\n"
	}
	return out
}

// location replica profileLines/renderRoutes do KaxaFirme.
// "websocket-compatible" e o location unico sem rotas: Upgrade quando o
// cliente pede, como o renderizador do KaxaFirme faz.
func location(r Route, connect, defaultRead, defaultSend int) string {
	long := r.Profile == "sse" || r.Profile == "websocket" || r.Profile == "websocket-compatible"
	read, send := r.ReadTimeout, r.SendTimeout
	if read == 0 {
		read = defaultRead
		if long {
			read = 3600
		}
	}
	if send == 0 {
		send = defaultSend
		if long {
			send = 3600
		}
	}
	head := "location " + r.Path
	if r.Match == "exact" {
		head = "location = " + r.Path
	}
	lines := []string{
		"proxy_pass $upstream_app;",
		"proxy_http_version 1.1;",
		"proxy_set_header Host $host;",
		"proxy_set_header X-Real-IP $remote_addr;",
		"proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;",
		"proxy_set_header X-Forwarded-Proto $scheme;",
		"proxy_set_header X-Forwarded-Host $host;",
		fmt.Sprintf("proxy_connect_timeout %ds;", connect),
	}
	switch r.Profile {
	case "websocket", "websocket-compatible":
		lines = append(lines, "proxy_set_header Upgrade $http_upgrade;", "proxy_set_header Connection $connection_upgrade;")
	default:
		lines = append(lines, `proxy_set_header Connection "";`)
	}
	switch r.Profile {
	case "sse":
		lines = append(lines, "proxy_buffering off;", "proxy_cache off;", "gzip off;", "chunked_transfer_encoding on;")
	case "static":
		lines = append(lines, `add_header Cache-Control "public, max-age=31536000, immutable" always;`)
	case "upload":
		lines = append(lines, "proxy_request_buffering off;")
	}
	lines = append(lines, fmt.Sprintf("proxy_read_timeout %ds;", read), fmt.Sprintf("proxy_send_timeout %ds;", send))
	if r.BodySize > 0 {
		lines = append(lines, fmt.Sprintf("client_max_body_size %dm;", r.BodySize))
	}
	return "    " + head + " {\n        " + strings.Join(lines, "\n        ") + "\n    }\n"
}

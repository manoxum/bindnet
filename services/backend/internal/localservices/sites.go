package localservices

import (
	"fmt"
	"strings"
)

type site struct {
	name, upstream string
	domains        []string
	redirect       bool
}

var sites = []site{
	{"bindnet.local.com", "http://gateway:80", []string{"bindnet.local.com", "admin.bindnet.local.com"}, false},
	// Gestao do nginx: o gateway entrega este Host ao painel do Bindnet
	// (pagina Nginx), que substituiu a UI do antigo nginx-ui.
	{"nginx.local.com", "http://gateway:80", []string{"nginx.local.com"}, true},
}

// legacySites sao versoes antigas geradas por este pacote que precisam
// ser trocadas: nginx.local.com apontava para a UI do nginx-ui
// (127.0.0.1:9000 dentro do proprio container), que deixou de existir.
var legacySites = []site{
	{"nginx.local.com", "http://127.0.0.1:9000", []string{"nginx.local.com"}, true},
}

// configuration usa nomes de serviço na rede privada, independentes do estágio.
func configuration(s site) string {
	var body strings.Builder
	for _, tls := range []bool{false, true} {
		body.WriteString("server {\n")
		if tls {
			fmt.Fprintf(&body, " listen 443 ssl;\n listen [::]:443 ssl;\n ssl_certificate /etc/nginx/ssl/%s/server.crt;\n ssl_certificate_key /etc/nginx/ssl/%s/server.key;\n", s.name, s.name)
		} else {
			body.WriteString(" listen 80;\n listen [::]:80;\n")
		}
		fmt.Fprintf(&body, " server_name %s;\n", strings.Join(s.domains, " "))
		if !tls && s.redirect {
			fmt.Fprintf(&body, " return 308 https://%s$request_uri;\n}\n", s.name)
			continue
		}
		fmt.Fprintf(&body, ` resolver 127.0.0.11 valid=10s ipv6=off;
 resolver_timeout 5s;
 set $service_upstream %s;
 client_max_body_size 128m;
 location / {
  proxy_pass $service_upstream;
  proxy_http_version 1.1;
  proxy_set_header Host $host;
  proxy_set_header X-Real-IP $remote_addr;
  proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
  proxy_set_header X-Forwarded-Proto $scheme;
  proxy_set_header Upgrade $http_upgrade;
  proxy_set_header Connection "upgrade";
  proxy_read_timeout 300s;
  proxy_buffering off;
 }
}
`, s.upstream)
	}
	return body.String()
}

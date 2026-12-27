// Package edgesite gera o site do nginx de borda de uma aplicacao integrada.
package edgesite

import (
	"fmt"

	"bindnet/backend/internal/nginxsites"
)

// Content gera o site da aplicacao; marker identifica-o como nosso.
func Content(appID, domain, container, port string) string {
	return fmt.Sprintf(`%s %s
# Gerado pelo Bindnet (Integracoes -> Aplicacoes). Editar pelo painel
# Nginx desliga a regeneracao automatica so se a primeira linha mudar.
server {
    listen 80;
    listen [::]:80;
    server_name %s;
    return 308 https://$host$request_uri;
}

server {
    listen 443 ssl;
    listen [::]:443 ssl;
    server_name %s;
    ssl_certificate /etc/nginx/ssl/%s/server.crt;
    ssl_certificate_key /etc/nginx/ssl/%s/server.key;
    ssl_protocols TLSv1.2 TLSv1.3;

    # Resolve o container a cada pedido: um container recriado (IP novo)
    # ou parado so faz este site responder 502.
    resolver 127.0.0.11 valid=10s ipv6=off;
    resolver_timeout 5s;
    set $app_upstream http://%s:%s;

    client_max_body_size 0;
    proxy_request_buffering off;

    location / {
        proxy_pass $app_upstream;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto https;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_read_timeout 3600s;
        proxy_send_timeout 3600s;
        proxy_buffering off;
    }
}
`, nginxsites.AppMarkerPrefix, appID, domain, domain, domain, domain, container, port)
}

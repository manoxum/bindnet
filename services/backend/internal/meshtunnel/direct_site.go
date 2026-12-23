package meshtunnel

import (
	"fmt"

	"bindnet/backend/internal/pairing"
	"bindnet/backend/internal/platform/config"
)

// directSiteName e o ficheiro do site do canal direto no nginx.
const directSiteName = "bindnet-mesh-direct"

// renderDirect gera o site que atende o canal direto dos outros Bindnets da
// rede: o backend so e publicado em 10.91.0.1, por isso o emparelhamento
// (e a troca de ficheiros) entra pelo nginx de borda, na porta 80, com o
// Host pairing.DirectDomain. So expoe a API de emparelhamento, que se
// autentica sozinha (pedido inicial aberto, o resto assinado).
func renderDirect(backendPort string) string {
	return fmt.Sprintf(`# Gerado pelo Bindnet: canal direto do emparelhamento entre Bindnets da rede.
# Nao editar a mao: e refeito pelo backend.
server {
    listen 80;
    listen [::]:80;
    server_name %[1]s;
    client_max_body_size 128m;
    location /_bindnet/pairing/ {
        client_max_body_size 64k;
        proxy_pass http://%[2]s:%[3]s/api/mesh/pairing/;
        proxy_set_header X-Bindnet-Channel direct;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
    location ~ ^/_bindnet/pairing/[0-9a-f-]+/files/ {
        client_max_body_size 128m;
        proxy_request_buffering off;
        proxy_read_timeout 1800s;
        proxy_send_timeout 1800s;
        rewrite ^/_bindnet/pairing/(.*)$ /api/mesh/pairing/$1 break;
        proxy_pass http://%[2]s:%[3]s;
        proxy_set_header X-Bindnet-Channel direct;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
    location ~ ^/_bindnet/pairing/[0-9a-f-]+/ssh$ {
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_buffering off;
        proxy_request_buffering off;
        proxy_read_timeout 86400s;
        proxy_send_timeout 86400s;
        rewrite ^/_bindnet/pairing/(.*)$ /api/mesh/pairing/$1 break;
        proxy_pass http://%[2]s:%[3]s;
        proxy_set_header X-Bindnet-Channel direct;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
    location / { return 404; }
}
`, pairing.DirectDomain, hostFromNginx, backendPort)
}

// syncDirect garante o site do canal direto; changed pede reload do nginx.
func (s *Service) syncDirect() (changed bool, err error) {
	site := renderDirect(config.Getenv("BACKEND_PORT", "8090"))
	if namedSiteContent(s.root, directSiteName) == site {
		return false, nil
	}
	return true, writeNamedSite(s.root, directSiteName, site)
}

package meshtunnel

import (
	"context"
	"fmt"

	"bindnet/backend/internal/exposure"
	"bindnet/backend/internal/pairing"
	"bindnet/backend/internal/platform/config"
)

// directSiteName e o ficheiro do site do canal direto no nginx.
const directSiteName = "bindnet-mesh-direct"

// directCertificateName e o certificado (CA local) do canal direto.
const directCertificateName = "bindnet-mesh-direct"

// renderDirect gera o site que atende o canal direto dos outros Bindnets da
// rede: o backend so e publicado em 10.91.0.1, por isso o emparelhamento
// (e a troca de ficheiros) entra pelo nginx de borda, na porta 80, com o
// Host pairing.DirectDomain. A porta 443 (certificado da CA local, que o outro
// lado recebeu no emparelhamento) serve os celulares: os servicos locais (nome
// em X-Bindnet-Host, com o token do emparelhamento) e o canal da VPN, que nunca
// vao em claro. O resto e so a API de emparelhamento, que se autentica sozinha
// (pedido inicial aberto, o resto assinado).
func renderDirect(names, plain []gatewayName, backendPort string) string {
	certificate, key := certificatePaths(directCertificateName)
	return fmt.Sprintf(`# Gerado pelo Bindnet: canal direto do emparelhamento entre Bindnets da rede.
# Nao editar a mao: e refeito pelo backend.
server {
    listen 80;
    listen [::]:80;
    listen 443 ssl;
    listen [::]:443 ssl;
    ssl_certificate %[4]s;
    ssl_certificate_key %[5]s;
    ssl_protocols TLSv1.2 TLSv1.3;
    server_name %[1]s;
    client_max_body_size 128m;
    set $bindnet_connection close;
    if ($http_upgrade != "") { set $bindnet_connection upgrade; }
    set $bindnet_clear $scheme$uri;
    if ($bindnet_clear ~ "^http/(?!_bindnet/)") { return 404; }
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
    location ~ ^/_bindnet/pairing/[0-9a-f-]+/(ssh|vpn)$ {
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
    location /_bindnet/ { return 404; }
%[6]s%[7]s}
# Descarga do app Android pelo IP deste computador (QR do painel); mais nada.
server {
    listen 80;
    listen [::]:80;
    server_name "~^\d{1,3}(?:\.\d{1,3}){3}$";
%[8]s    location / { return 404; }
}
`, pairing.DirectDomain, hostFromNginx, backendPort, certificate, key, exposure.AuthorizeLocation("$http_x_bindnet_host", true), serviceLocation(names, plain), appLocation(backendPort))
}

// syncDirect garante o site do canal direto; changed pede reload do nginx.
func (s *Service) syncDirect(ctx context.Context) (changed bool, err error) {
	names, plain, err := s.phoneNames(ctx)
	if err != nil {
		return false, err
	}
	site := renderDirect(names, plain, config.Getenv("BACKEND_PORT", "8090"))
	if namedSiteContent(s.root, directSiteName) == site {
		return false, nil
	}
	if err := s.ensureCert(directCertificateName, []string{pairing.DirectDomain}); err != nil {
		return false, fmt.Errorf("falha ao emitir o certificado do canal direto: %w", err)
	}
	return true, writeNamedSite(s.root, directSiteName, site)
}

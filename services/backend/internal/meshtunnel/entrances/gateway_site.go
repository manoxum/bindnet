package entrances

import (
	"fmt"
	"regexp"
	"strings"

	"bindnet/backend/internal/exposure"
	"bindnet/backend/internal/meshtunnel/sites"
)

// O gateway reverso e a entrada deste no pelo Pangolin: o recurso escolhido
// no painel entrega sempre com Host/SNI GatewayDomain (o Pangolin troca o
// Host pelo dominio local do recurso), e este site escolhe o servico pelo
// nome pedido em X-Bindnet-Host. So passam nomes concretos deste no (ver
// OwnNames): nunca o painel, os TLDs locais nem as zonas de outros nos.
// A excecao e o celular do dono: com um emparelhado, entram tambem os nomes do
// Catalog, que a autorizacao so deixa passar a quem os recebeu.
// Cada pedido passa ainda pela autorizacao do emparelhamento (token de um
// Bindnet emparelhado a quem o nome foi oferecido). Pelo mesmo site o
// vizinho consulta a descoberta (/_bindnet/discover/*, assinada), a CA
// (/_bindnet/ca) e a API de emparelhamento (/_bindnet/pairing/*).

const (
	// GatewayDomain e o dominio local (Host/SNI) do recurso Pangolin.
	GatewayDomain = "mesh-gateway.bindnet.internal"
	// GatewaySiteName e o ficheiro do site no nginx.
	GatewaySiteName = "bindnet-mesh-gateway"
	// GatewayCertificateName e o certificado (CA local) do site.
	GatewayCertificateName = "bindnet-mesh-gateway"
	// hostFromNginx e o host visto do container nginx-ui (rede "proxy" do
	// compose): dns-provider e backend correm com network_mode: host.
	hostFromNginx = "10.91.0.1"
)

// RenderGateway gera o site do gateway; os nomes ja chegam validados.
func RenderGateway(publicURL string, names, plain []Name, discoverPort, backendPort string) string {
	certificate, key := sites.CertificatePaths(GatewayCertificateName)
	var body strings.Builder
	fmt.Fprintf(&body, "# Gerado pelo Bindnet: gateway reverso da malha (entrada publica %s).\n# Nao editar a mao: e refeito a partir das zonas e servicos expostos.\n", publicURL)
	fmt.Fprintf(&body, `server {
    listen 80;
    listen [::]:80;
    listen 443 ssl;
    listen [::]:443 ssl;
    ssl_certificate %s;
    ssl_certificate_key %s;
    ssl_protocols TLSv1.2 TLSv1.3;
    server_name ~^%s$;
    client_max_body_size 128m;
    set $bindnet_connection close;
    if ($http_upgrade != "") { set $bindnet_connection upgrade; }
    location = /_bindnet/discover/info { proxy_pass http://%s:%s/discover/info; }
    location = /_bindnet/discover/routes { proxy_pass http://%s:%s/discover/routes; }
    location = /_bindnet/ca { proxy_pass http://%s:%s/api/mesh/ca; }
    location /_bindnet/pairing/ {
        client_max_body_size 64k;
        proxy_pass http://%s:%s/api/mesh/pairing/;
        proxy_set_header X-Bindnet-Channel gateway;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
    location ~ ^/_bindnet/pairing/[0-9a-f-]+/files/ {
        client_max_body_size 128m;
        proxy_request_buffering off;
        proxy_read_timeout 1800s;
        proxy_send_timeout 1800s;
        rewrite ^/_bindnet/pairing/(.*)$ /api/mesh/pairing/$1 break;
        proxy_pass http://%s:%s;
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
        proxy_pass http://%s:%s;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
    location ~ ^/_bindnet/files/(s|box)/[A-Za-z0-9_-]+$ {
        client_max_body_size 128m;
        proxy_request_buffering off;
        proxy_read_timeout 1800s;
        proxy_send_timeout 1800s;
        rewrite ^/_bindnet/files/(.*)$ /api/files/pub/$1 break;
        proxy_pass http://%s:%s;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
    location ~ ^/_bindnet/files/r/[A-Za-z0-9_-]+(/[^?]*)?$ {
        proxy_buffering off;
        proxy_read_timeout 1800s;
        proxy_send_timeout 1800s;
        rewrite ^/_bindnet/files/(.*)$ /api/files/pub/$1 break;
        proxy_pass http://%s:%s;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    }
%s    location /_bindnet/ { return 404; }
%s%s}
`, certificate, key, regexp.QuoteMeta(GatewayDomain), hostFromNginx, discoverPort, hostFromNginx, discoverPort, hostFromNginx, backendPort,
		hostFromNginx, backendPort, hostFromNginx, backendPort, hostFromNginx, backendPort, hostFromNginx, backendPort, hostFromNginx, backendPort,
		appLocation(backendPort), exposure.AuthorizeLocation("$http_x_bindnet_host", true), serviceLocation(names, plain))
	return body.String()
}

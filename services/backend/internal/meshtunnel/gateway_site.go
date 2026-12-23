package meshtunnel

import (
	"fmt"

	"bindnet/backend/internal/exposure"
	"regexp"
	"sort"
	"strings"
)

// O gateway reverso e a entrada deste no pelo Pangolin: o recurso escolhido
// no painel entrega sempre com Host/SNI GatewayDomain (o Pangolin troca o
// Host pelo dominio local do recurso), e este site escolhe o servico pelo
// nome pedido em X-Bindnet-Host. So passam nomes concretos deste no (ver
// gatewayNames): nunca o painel, os TLDs locais nem as zonas de outros nos
// (o gateway nao reencaminha para fora).
// Cada pedido passa ainda pela autorizacao do emparelhamento (token de um
// Bindnet emparelhado a quem o nome foi oferecido). Pelo mesmo site o
// vizinho consulta a descoberta (/_bindnet/discover/*, assinada), a CA
// (/_bindnet/ca) e a API de emparelhamento (/_bindnet/pairing/*).

const (
	// GatewayDomain e o dominio local (Host/SNI) do recurso Pangolin.
	GatewayDomain = "mesh-gateway.bindnet.internal"
	// gatewaySiteName e o ficheiro do site no nginx.
	gatewaySiteName = "bindnet-mesh-gateway"
	// gatewayCertificateName e o certificado (CA local) do site.
	gatewayCertificateName = "bindnet-mesh-gateway"
	// hostFromNginx e o host visto do container nginx-ui (rede "proxy" do
	// compose): dns-provider e backend correm com network_mode: host.
	hostFromNginx = "10.91.0.1"
)

// gatewayName e um nome que o gateway aceita em X-Bindnet-Host; com
// Subdomains aceita so os subdominios (server_name *.nome) - o nome em si so
// entra se tambem for um nome concreto.
type gatewayName struct {
	Name       string
	Subdomains bool
}

// gatewayNames devolve os nomes concretos que o gateway encaminha: os
// expostos na malha e os server_name do nginx dentro das zonas proprias
// (DOMAINS), fora dos TLDs locais. Nunca um sufixo inteiro da zona: um nome
// sem site proprio cairia no default_server do nginx (painel, portal...).
func gatewayNames(domains []string, exposed []gatewayName, hosts, wildcards, localTLDs []string) []gatewayName {
	var own []string
	for _, domain := range domains {
		if zone := strings.ToLower(strings.Trim(strings.TrimSpace(domain), ".")); strings.Contains(zone, ".") {
			own = append(own, zone)
		}
	}
	seen := map[gatewayName]bool{}
	var names []gatewayName
	add := func(candidate gatewayName, needOwnZone bool) {
		candidate.Name = strings.ToLower(strings.Trim(strings.TrimSpace(candidate.Name), "."))
		if !strings.Contains(candidate.Name, ".") || !domainPattern.MatchString(candidate.Name) || seen[candidate] {
			return
		}
		for _, tld := range localTLDs {
			if under(candidate.Name, tld) {
				return
			}
		}
		if needOwnZone && !underAny(candidate.Name, own) {
			return
		}
		seen[candidate] = true
		names = append(names, candidate)
	}
	for _, name := range exposed {
		add(gatewayName{Name: name.Name}, false)
		if name.Subdomains {
			add(name, false)
		}
	}
	for _, host := range hosts {
		add(gatewayName{Name: host}, true)
	}
	for _, zone := range wildcards {
		add(gatewayName{Name: strings.TrimPrefix(zone, "*."), Subdomains: true}, true)
	}
	sort.Slice(names, func(i, j int) bool {
		if names[i].Name != names[j].Name {
			return names[i].Name < names[j].Name
		}
		return !names[i].Subdomains
	})
	return names
}

func underAny(name string, zones []string) bool {
	for _, zone := range zones {
		if under(name, zone) {
			return true
		}
	}
	return false
}

// gatewayPattern monta a regex (ancorada) dos nomes aceites.
func gatewayPattern(names []gatewayName) string {
	parts := make([]string, len(names))
	for i, name := range names {
		parts[i] = regexp.QuoteMeta(name.Name)
		if name.Subdomains {
			parts[i] = `(?:[a-z0-9-]+\.)+` + parts[i]
		}
	}
	return "^(?:" + strings.Join(parts, "|") + ")$"
}

// renderGateway gera o site do gateway; zones ja chegam validadas.
func renderGateway(publicURL string, names []gatewayName, discoverPort, backendPort string) string {
	certificate, key := certificatePaths(gatewayCertificateName)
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
    set $gateway_connection close;
    if ($http_upgrade != "") { set $gateway_connection upgrade; }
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
    location ~ ^/_bindnet/pairing/[0-9a-f-]+/ssh$ {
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
    location /_bindnet/ { return 404; }
%s    location / {
`, certificate, key, regexp.QuoteMeta(GatewayDomain), hostFromNginx, discoverPort, hostFromNginx, discoverPort, hostFromNginx, backendPort,
		hostFromNginx, backendPort, hostFromNginx, backendPort, hostFromNginx, backendPort, hostFromNginx, backendPort, hostFromNginx, backendPort, exposure.AuthorizeLocation("$http_x_bindnet_host", true))
	if len(names) == 0 {
		body.WriteString("        return 421;\n    }\n}\n")
		return body.String()
	}
	fmt.Fprintf(&body, `        set $bindnet_target $http_x_bindnet_host;
        if ($bindnet_target !~* "%s") { return 421; }
        auth_request /_bindnet_authz;
        proxy_set_header X-Bindnet-Pairing "";
        proxy_pass https://127.0.0.1:443;
        proxy_ssl_server_name on;
        proxy_ssl_name $bindnet_target;
        proxy_ssl_verify off;
        proxy_http_version 1.1;
        proxy_set_header Host $bindnet_target;
        proxy_set_header X-Bindnet-Host "";
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto https;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection $gateway_connection;
        proxy_read_timeout 300s;
        proxy_buffering off;
    }
}
`, gatewayPattern(names))
	return body.String()
}

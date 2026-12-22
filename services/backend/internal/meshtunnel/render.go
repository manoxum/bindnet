package meshtunnel

import (
	"fmt"
	"regexp"
	"strings"
)

const siteFilePrefix = "bindnet-tunnel-"

// certificatePaths segue o layout do nginx-ui usado pela sincronizacao de
// certificados: /etc/nginx/ssl/<nome>/.
func certificatePaths(domain string) (string, string) {
	dir := "/etc/nginx/ssl/" + domain
	return dir + "/server.crt", dir + "/server.key"
}

// render gera o site do tunel de uma zona remota: atende a zona e todos os
// subdominios (server_name em regex, que a descoberta de sites ignora - o
// tunel nao vira "servico local") e reparte os pedidos pelos canais do no
// remoto (round-robin do nginx; um canal que falha sai da roda por 30s e o
// pedido passa ao seguinte). Quando o dono tem gateway Pangolin, o pedido
// vai por ele se nenhum canal responder (ou sempre, sem canal direto).
// Dominio, IPs e gateway ja chegam validados.
func render(tunnel Tunnel) string {
	id := strings.ReplaceAll(tunnel.Domain, ".", "_")
	serverName := fmt.Sprintf("~^(?:[a-z0-9-]+\\.)*%s$", regexp.QuoteMeta(tunnel.Domain))
	certificate, key := certificatePaths(certificateName(tunnel))

	var body strings.Builder
	fmt.Fprintf(&body, "# Gerado pelo Bindnet: tunel local para %s (%s) pelos canais %s; gateway: %s.\n# Nao editar a mao: e refeito a partir das rotas da malha.\n",
		tunnel.Domain, tunnel.Owner, strings.Join(tunnel.Hops, ", "), orNone(tunnel.Gateway))
	if len(tunnel.Hops) > 0 {
		for _, port := range []string{"80", "443"} {
			fmt.Fprintf(&body, "upstream bindnet_tunnel_%s_%s {\n", id, port)
			for _, hop := range tunnel.Hops {
				fmt.Fprintf(&body, "    server %s:%s max_fails=1 fail_timeout=30s;\n", hop, port)
			}
			body.WriteString("}\n")
		}
	}
	for _, tls := range []bool{false, true} {
		body.WriteString("server {\n")
		if tls {
			fmt.Fprintf(&body, "    listen 443 ssl;\n    listen [::]:443 ssl;\n    ssl_certificate %s;\n    ssl_certificate_key %s;\n    ssl_protocols TLSv1.2 TLSv1.3;\n", certificate, key)
		} else {
			body.WriteString("    listen 80;\n    listen [::]:80;\n")
		}
		fmt.Fprintf(&body, "    server_name %s;\n    client_max_body_size 128m;\n", serverName)
		body.WriteString("    set $tunnel_connection close;\n    if ($http_upgrade != \"\") { set $tunnel_connection upgrade; }\n")
		if tunnel.Gateway != "" {
			fmt.Fprintf(&body, "    resolver 127.0.0.11 valid=30s ipv6=off;\n    resolver_timeout 5s;\n    set $bindnet_gateway %s;\n", tunnel.Gateway)
		}
		if len(tunnel.Hops) == 0 {
			body.WriteString("    location / {\n" + gatewayProxy(tunnel.Gateway) + "    }\n}\n")
			continue
		}
		body.WriteString("    location / {\n" + directProxy(id, tls))
		if tunnel.Gateway != "" {
			body.WriteString("        error_page 502 504 = @bindnet_gateway;\n    }\n    location @bindnet_gateway {\n" + gatewayProxy(tunnel.Gateway))
		}
		body.WriteString("    }\n}\n")
	}
	return body.String()
}

func orNone(value string) string {
	if value == "" {
		return "nenhum"
	}
	return value
}

// directProxy reparte o pedido pelos canais diretos do no remoto.
func directProxy(id string, tls bool) string {
	upstream := fmt.Sprintf("        proxy_pass http://bindnet_tunnel_%s_80;\n", id)
	if tls {
		upstream = fmt.Sprintf("        proxy_pass https://bindnet_tunnel_%s_443;\n        proxy_ssl_server_name on;\n        proxy_ssl_name $host;\n        proxy_ssl_verify off;\n", id)
	}
	return upstream + `        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection $tunnel_connection;
        proxy_connect_timeout 3s;
        proxy_next_upstream error timeout http_502 http_503 http_504;
        proxy_next_upstream_tries 0;
        proxy_read_timeout 300s;
        proxy_buffering off;
`
}

// gatewayProxy leva o pedido ao gateway Pangolin do dono: o Pangolin
// encaminha pelo Host do proprio recurso, por isso o nome pedido segue em
// X-Bindnet-Host e o site do gateway do outro lado escolhe o servico por
// ele. O certificado do gateway e publico e e verificado.
func gatewayProxy(gateway string) string {
	authority := strings.TrimPrefix(gateway, "https://")
	return fmt.Sprintf(`        proxy_pass $bindnet_gateway;
        proxy_ssl_server_name on;
        proxy_ssl_name %s;
        proxy_ssl_verify on;
        proxy_ssl_verify_depth 4;
        proxy_ssl_trusted_certificate /etc/ssl/certs/ca-certificates.crt;
        proxy_http_version 1.1;
        proxy_set_header Host %s;
        proxy_set_header X-Bindnet-Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection $tunnel_connection;
        proxy_connect_timeout 10s;
        proxy_read_timeout 300s;
        proxy_buffering off;
`, gatewayHost(gateway), authority)
}

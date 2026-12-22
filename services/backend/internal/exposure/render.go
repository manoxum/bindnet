package exposure

import (
	"fmt"
	"strings"
)

// certificatePaths segue o layout do nginx-ui usado pela sincronizacao de
// certificados (cert.nginxUICertificatePaths): /etc/nginx/ssl/<nome>/.
func certificatePaths(fqdn string) (string, string) {
	dir := "/etc/nginx/ssl/" + fqdn
	return dir + "/server.crt", dir + "/server.key"
}

// render gera o site da exposicao. O pedido volta ao proprio nginx com o
// Host do servico original, para reaproveitar tudo o que esse site ja faz
// (upstream, TLS, cabecalhos). originTLS escolhe a porta: um site com TLS
// costuma redirecionar a porta 80 para HTTPS, o que daria laco aqui.
// fqdn e service ja chegam validados (so [a-z0-9.-]).
func render(fqdn, service string, originTLS bool) string {
	var upstream string
	if originTLS {
		upstream = fmt.Sprintf("        proxy_pass https://127.0.0.1:443;\n        proxy_ssl_server_name on;\n        proxy_ssl_name %s;\n        proxy_ssl_verify off;\n", service)
	} else {
		upstream = "        proxy_pass http://127.0.0.1:80;\n"
	}
	location := upstream + fmt.Sprintf(`        proxy_http_version 1.1;
        proxy_set_header Host %[1]s;
        proxy_set_header X-Forwarded-Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection $exposure_connection;
        proxy_redirect https://%[1]s/ $scheme://$host/;
        proxy_redirect http://%[1]s/ $scheme://$host/;
        proxy_read_timeout 300s;
        proxy_buffering off;
`, service)
	certificate, key := certificatePaths(fqdn)

	var body strings.Builder
	fmt.Fprintf(&body, "# Gerado pelo Bindnet: expõe %s na malha como %s. Não editar à mão;\n# remova pela aba Serviços do nó local no painel.\n", service, fqdn)
	for _, tls := range []bool{false, true} {
		body.WriteString("server {\n")
		if tls {
			fmt.Fprintf(&body, "    listen 443 ssl;\n    listen [::]:443 ssl;\n    ssl_certificate %s;\n    ssl_certificate_key %s;\n    ssl_protocols TLSv1.2 TLSv1.3;\n", certificate, key)
		} else {
			body.WriteString("    listen 80;\n    listen [::]:80;\n")
		}
		fmt.Fprintf(&body, "    server_name %s;\n    client_max_body_size 128m;\n", fqdn)
		body.WriteString("    set $exposure_connection close;\n    if ($http_upgrade != \"\") { set $exposure_connection upgrade; }\n")
		body.WriteString("    location / {\n" + location + "    }\n}\n")
	}
	return body.String()
}

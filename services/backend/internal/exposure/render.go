package exposure

import (
	"fmt"
	"regexp"
	"strings"
)

// certificatePaths segue o layout do nginx-ui usado pela sincronizacao de
// certificados (cert.nginxCertificatePaths): /etc/nginx/ssl/<nome>/.
func certificatePaths(fqdn string) (string, string) {
	dir := "/etc/nginx/ssl/" + fqdn
	return dir + "/server.crt", dir + "/server.key"
}

// render gera o site da exposicao. O pedido volta ao proprio nginx com o
// Host do servico original, para reaproveitar tudo o que esse site ja faz
// (upstream, TLS, cabecalhos). originTLS escolhe a porta: um site com TLS
// costuma redirecionar a porta 80 para HTTPS, o que daria laco aqui.
// wildcard (servico do tipo zona): atende fqdn e *.fqdn e leva cada
// subdominio para o mesmo subdominio do servico (app.flowcore.xcosta.bnet.com
// -> app.flowcore.local.com).
// So este computador e os Bindnets emparelhados a quem o nome foi oferecido
// passam (auth_request, ver authz.go).
// fqdn e service ja chegam validados (so [a-z0-9.-]).
func render(fqdn, service string, originTLS, wildcard bool) string {
	serverName := fqdn
	hostLine := fmt.Sprintf("    set $exposure_host %s;\n", service)
	redirect := fmt.Sprintf("        proxy_redirect https://%[1]s/ $scheme://$host/;\n        proxy_redirect http://%[1]s/ $scheme://$host/;\n", service)
	if wildcard {
		serverName = fmt.Sprintf("~^(?<exposure_sub>(?:[a-z0-9-]+\\.)*)%s$", regexp.QuoteMeta(fqdn))
		hostLine = fmt.Sprintf("    set $exposure_host \"${exposure_sub}%s\";\n", service)
		redirect = fmt.Sprintf("        proxy_redirect ~*^https?://((?:[a-z0-9-]+\\.)*)%s(/.*)?$ $scheme://$1%s$2;\n", regexp.QuoteMeta(service), fqdn)
	}

	// Origin e Referer chegam do browser com o nome da malha; muitos servicos
	// (CSRF, CORS) so aceitam o proprio nome, por isso seguem com o DNS do
	// servico original, tal como o Host.
	namePattern := regexp.QuoteMeta(fqdn)
	if wildcard {
		namePattern = "((?:[a-z0-9-]+\\.)*)" + namePattern
	} else {
		namePattern = "()" + namePattern
	}
	rewriteHeaders := fmt.Sprintf("    set $exposure_origin $http_origin;\n    if ($http_origin ~* \"^(https?)://%[1]s(?::[0-9]+)?$\") { set $exposure_origin \"$1://%[2]s%[3]s\"; }\n    set $exposure_referer $http_referer;\n    if ($http_referer ~* \"^(https?)://%[1]s(?::[0-9]+)?(/.*)?$\") { set $exposure_referer \"$1://%[2]s%[3]s$3\"; }\n", namePattern, "$2", service)

	var upstream string
	if originTLS {
		upstream = "        proxy_pass https://127.0.0.1:443;\n        proxy_ssl_server_name on;\n        proxy_ssl_name $exposure_host;\n        proxy_ssl_verify off;\n"
	} else {
		upstream = "        proxy_pass http://127.0.0.1:80;\n"
	}
	location := upstream + `        proxy_http_version 1.1;
        proxy_set_header Host $exposure_host;
        proxy_set_header X-Forwarded-Host $host;
        proxy_set_header Origin $exposure_origin;
        proxy_set_header Referer $exposure_referer;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection $exposure_connection;
` + redirect + `        proxy_read_timeout 300s;
        proxy_buffering off;
`
	certificate, key := certificatePaths(fqdn)
	exposed := fqdn
	if wildcard {
		exposed = fqdn + " e *." + fqdn
	}

	var body strings.Builder
	fmt.Fprintf(&body, "# Gerado pelo Bindnet: expõe %s na malha como %s. Não editar à mão;\n# remova pela aba Serviços do nó local no painel.\n", service, exposed)
	for _, tls := range []bool{false, true} {
		body.WriteString("server {\n")
		if tls {
			fmt.Fprintf(&body, "    listen 443 ssl;\n    listen [::]:443 ssl;\n    ssl_certificate %s;\n    ssl_certificate_key %s;\n    ssl_protocols TLSv1.2 TLSv1.3;\n", certificate, key)
		} else {
			body.WriteString("    listen 80;\n    listen [::]:80;\n")
		}
		fmt.Fprintf(&body, "    server_name %s;\n    client_max_body_size 128m;\n", serverName)
		body.WriteString(hostLine)
		body.WriteString(rewriteHeaders)
		body.WriteString("    set $exposure_connection close;\n    if ($http_upgrade != \"\") { set $exposure_connection upgrade; }\n")
		body.WriteString(AuthorizeLocation("$host", false))
		body.WriteString("    location / {\n" + authorizeDirectives + location + "    }\n}\n")
	}
	return body.String()
}

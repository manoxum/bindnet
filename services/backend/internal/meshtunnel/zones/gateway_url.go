package zones

import (
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// O gateway de um no e a URL publica de um recurso Pangolin que entrega no
// site bindnet-mesh-gateway desse no (ver entrances/gateway_site.go). Vem da malha
// (anunciado pelo dono com cada rota) ou de um peer configurado pela URL, e
// acaba na config do nginx: so passa uma origem HTTPS de nome DNS publico.

// NormalizeGateway devolve https://host[:porta] ou "" quando invalido.
func NormalizeGateway(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" || (u.Path != "" && u.Path != "/") {
		return ""
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if net.ParseIP(host) != nil || len(host) > 253 || !DomainPattern.MatchString(host) {
		return ""
	}
	if port := u.Port(); port != "" && port != "443" {
		number, err := strconv.Atoi(port)
		if err != nil || number < 1 || number > 65535 {
			return ""
		}
		return "https://" + host + ":" + port
	}
	return "https://" + host
}

// GatewayHost devolve o host (sem porta) de um gateway ja normalizado.
func GatewayHost(gateway string) string {
	u, err := url.Parse(gateway)
	if err != nil {
		return ""
	}
	return u.Hostname()
}

var DomainPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)

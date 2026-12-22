package meshtunnel

import (
	"net"
	"net/url"
	"strconv"
	"strings"
)

// O gateway de um no e a URL publica de um recurso Pangolin que entrega no
// site bindnet-mesh-gateway desse no (ver gateway_site.go). Vem da malha
// (anunciado pelo dono com cada rota) ou de um peer configurado pela URL, e
// acaba na config do nginx: so passa uma origem HTTPS de nome DNS publico.

// normalizeGateway devolve https://host[:porta] ou "" quando invalido.
func normalizeGateway(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" || (u.Path != "" && u.Path != "/") {
		return ""
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if net.ParseIP(host) != nil || len(host) > 253 || !domainPattern.MatchString(host) {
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

// gatewayHost devolve o host (sem porta) de um gateway ja normalizado.
func gatewayHost(gateway string) string {
	u, err := url.Parse(gateway)
	if err != nil {
		return ""
	}
	return u.Hostname()
}

// routeGateway escolhe o gateway da rota: o anunciado pelo dono e, sem ele,
// um canal configurado pela URL do gateway. Nomes da malha ou locais sao
// recusados: resolveriam pelo proprio dns-provider e o tunel voltaria a si.
func routeGateway(route remoteRoute, allowed scope) string {
	candidates := []string{route.Gateway}
	for _, hop := range append([]string{route.NextHop}, route.NextHops...) {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(hop)), "https://") {
			candidates = append(candidates, hop)
		}
	}
	for _, candidate := range candidates {
		gateway := normalizeGateway(candidate)
		if gateway != "" && !allowed.covers(gatewayHost(gateway)) {
			return gateway
		}
	}
	return ""
}

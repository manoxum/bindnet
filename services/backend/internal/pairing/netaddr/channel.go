package netaddr

import (
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"bindnet/backend/internal/pairing/model"
)

// Canal de um no: host:porta da descoberta (rede) ou URL do gateway
// Pangolin (https://dominio). O painel (backend) do outro no atende em
// http://host:<porta do painel> ou, pelo gateway, em /_bindnet/pairing.

// normalizeGateway devolve https://host[:porta] ou "".
func NormalizeGateway(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return ""
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if net.ParseIP(host) != nil || !model.ServicePattern.MatchString(host) {
		return ""
	}
	if port := u.Port(); port != "" && port != "443" {
		if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
			return ""
		}
		return "https://" + host + ":" + port
	}
	return "https://" + host
}

// normalizeChannel valida host:porta ou URL de gateway.
func NormalizeChannel(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.Contains(raw, "://") {
		return NormalizeGateway(raw)
	}
	host, port, err := net.SplitHostPort(raw)
	if err != nil || host == "" || strings.ContainsAny(host, "/?#@ ") {
		return ""
	}
	if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
		return ""
	}
	return net.JoinHostPort(strings.ToLower(host), port)
}

// DirectDomain e o Host que o nginx de borda do outro no reconhece para o
// canal direto (ver meshtunnel.renderDirect): o backend nao e publicado fora
// do host, so o nginx (porta 80), que encaminha /_bindnet/pairing/.
const DirectDomain = "mesh-direct.bindnet.internal"

// DirectPort e a porta HTTP do nginx de borda do outro no.
const DirectPort = "80"

// ApplyHost poe o Host do canal direto nos pedidos HTTP em claro (os do
// gateway, HTTPS, ja levam o dominio publico).
func ApplyHost(req *http.Request) {
	if req.URL.Scheme == "http" {
		req.Host = DirectDomain
	}
}

// pairingBase devolve a base da API de emparelhamento do outro no; o
// canal direto passa pelo nginx de borda (panelPort e a porta dele).
func Base(channel, panelPort string) string {
	if strings.HasPrefix(channel, "https://") {
		return channel + "/_bindnet/pairing"
	}
	host, _, err := net.SplitHostPort(channel)
	if err != nil {
		return ""
	}
	return "http://" + net.JoinHostPort(host, panelPort) + "/_bindnet/pairing"
}

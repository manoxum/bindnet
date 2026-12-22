package core

import (
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

var gatewayHostPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)

// SetGateway troca a URL publica (Pangolin) deste no.
func (c *Config) SetGateway(gateway string) {
	c.gateway.Store(&gateway)
}

// Gateway devolve a URL publica deste no ("" sem gateway).
func (c *Config) Gateway() string {
	if gateway := c.gateway.Load(); gateway != nil {
		return *gateway
	}
	return ""
}

// NormalizeGateway aceita so a origem HTTPS de um nome DNS publico
// (https://host[:porta]), sem caminho, credenciais, parametros nem IP
// literal, e devolve-a normalizada. A URL vem de outros nos da malha e
// acaba na config do nginx: tudo o resto e recusado.
func NormalizeGateway(raw string) (string, bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" || (u.Path != "" && u.Path != "/") {
		return "", false
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if net.ParseIP(host) != nil || len(host) > 253 || !gatewayHostPattern.MatchString(host) {
		return "", false
	}
	if port := u.Port(); port != "" {
		number, err := strconv.Atoi(port)
		if err != nil || number < 1 || number > 65535 {
			return "", false
		}
		if number != 443 {
			return "https://" + host + ":" + port, true
		}
	}
	return "https://" + host, true
}

// AcceptGateway valida um gateway anunciado por outro no: alem do formato,
// o nome nao pode cair na malha nem nos TLDs locais - esses nomes resolvem
// pelo proprio dns-provider e o tunel voltaria para dentro da malha.
func (c *Config) AcceptGateway(raw string) string {
	gateway, ok := NormalizeGateway(raw)
	if !ok {
		return ""
	}
	u, _ := url.Parse(gateway)
	if c.insideMesh(u.Hostname()) {
		return ""
	}
	return gateway
}

func (c *Config) insideMesh(host string) bool {
	under := func(zone string) bool { return host == zone || strings.HasSuffix(host, "."+zone) }
	for tld := range c.TLDs {
		if under(strings.ToLower(tld)) {
			return true
		}
	}
	for zone := range c.DomainZones {
		zone = strings.ToLower(strings.Trim(zone, "."))
		if under(zone) {
			return true
		}
		if parent := zone[strings.Index(zone, ".")+1:]; strings.Contains(zone, ".") && strings.Contains(parent, ".") && under(parent) {
			return true
		}
	}
	return false
}

// IsGatewayAddress informa se o endereco de um peer e uma URL de gateway
// (https://...) em vez de host:porta.
func IsGatewayAddress(address string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(address)), "https://")
}

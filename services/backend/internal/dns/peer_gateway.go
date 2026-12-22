package dns

import (
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strings"
)

// Um peer direto e host:porta (canal na rede) ou a URL do gateway Pangolin
// do outro Bindnet (https://bindnet.exemplo.com), por onde o dns-provider
// consulta a descoberta e o tunel local chega aos servicos quando o no esta
// longe. Ver services/backend/internal/meshtunnel/gateway_site.go.

var gatewayHostPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)

// normalizePeerGateway devolve https://host[:porta] ou "" quando invalido.
func normalizePeerGateway(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" || (u.Path != "" && u.Path != "/") {
		return ""
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if net.ParseIP(host) != nil || len(host) > 253 || !gatewayHostPattern.MatchString(host) {
		return ""
	}
	if port := u.Port(); port != "" && port != "443" {
		return "https://" + host + ":" + port
	}
	return "https://" + host
}

// normalizePeerAddresses valida a lista de peers: URLs de gateway saem
// normalizadas; host:porta passa como esta. Outro esquema ou caminho e
// recusado (o dns-provider usaria o valor numa URL).
func normalizePeerAddresses(peers []string) ([]string, error) {
	result := make([]string, 0, len(peers))
	for _, peer := range peers {
		if strings.Contains(peer, "://") {
			gateway := normalizePeerGateway(peer)
			if gateway == "" {
				return nil, fmt.Errorf("endereço de Bindnet inválido: %s (use host:porta ou https://dominio-do-gateway)", peer)
			}
			result = append(result, gateway)
			continue
		}
		if strings.ContainsAny(peer, "/?#@") {
			return nil, fmt.Errorf("endereço de Bindnet inválido: %s (use host:porta ou https://dominio-do-gateway)", peer)
		}
		result = append(result, peer)
	}
	return result, nil
}

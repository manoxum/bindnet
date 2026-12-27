package tunnels

import (
	"strings"

	"bindnet/backend/internal/meshtunnel/zones"
)

// routeGateway escolhe o gateway da rota: o anunciado pelo dono e, sem ele,
// um canal configurado pela URL do gateway. Nomes da malha ou locais sao
// recusados: resolveriam pelo proprio dns-provider e o tunel voltaria a si.
func routeGateway(route RemoteRoute, allowed zones.Scope) string {
	candidates := []string{route.Gateway}
	for _, hop := range append([]string{route.NextHop}, route.NextHops...) {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(hop)), "https://") {
			candidates = append(candidates, hop)
		}
	}
	for _, candidate := range candidates {
		gateway := zones.NormalizeGateway(candidate)
		if gateway != "" && !allowed.Covers(zones.GatewayHost(gateway)) {
			return gateway
		}
	}
	return ""
}

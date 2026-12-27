package peerca

import (
	"context"
	"database/sql"
	"net"
	neturl "net/url"
	"strings"
)

// knownPeerHosts devolve os canais e gateways dos emparelhamentos ativos e os canais
// das rotas da malha.
func knownPeerHosts(ctx context.Context, db *sql.DB) (map[string]bool, error) {
	hosts := map[string]bool{}
	add := func(value string) {
		value = strings.TrimSpace(value)
		if gateway := gatewayOrigin(value); gateway != "" {
			hosts[gateway] = true
			return
		}
		if host, _, err := net.SplitHostPort(value); err == nil {
			value = host
		}
		if value != "" {
			hosts[strings.ToLower(value)] = true
		}
	}
	rows, err := db.QueryContext(ctx, `SELECT unnest(channels) FROM mesh_pairings WHERE state = 'active'
UNION SELECT peer_gateway FROM mesh_pairings WHERE state = 'active' AND peer_gateway <> ''
UNION SELECT next_hop FROM discover_routes
UNION SELECT unnest(next_hops) FROM discover_routes
UNION SELECT owner_gateway FROM discover_routes WHERE owner_gateway <> ''`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, err
		}
		add(value)
	}
	return hosts, rows.Err()
}

// gatewayOrigin devolve https://host[:porta] de um endereco de gateway
// Pangolin (peer configurado pela URL), ou "" para host:porta.
func gatewayOrigin(value string) string {
	u, err := neturl.Parse(strings.TrimSpace(value))
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || (u.Path != "" && u.Path != "/") {
		return ""
	}
	return "https://" + strings.ToLower(u.Host)
}

package store

import (
	"context"
	"database/sql"
	"strings"
)

// LoadTunnelDomains le as zonas remotas com site de tunel ativo no nginx
// deste no (tabela mesh_tunnels, escrita pelo backend - ver
// services/backend/internal/meshtunnel). Sem a tabela (migracao ainda nao
// aplicada) devolve vazio, sem erro.
func LoadTunnelDomains(ctx context.Context, db *sql.DB) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT domain FROM mesh_tunnels ORDER BY domain`)
	if err != nil {
		if strings.Contains(err.Error(), "mesh_tunnels") && strings.Contains(err.Error(), "does not exist") {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()
	var domains []string
	for rows.Next() {
		var domain string
		if err := rows.Scan(&domain); err != nil {
			return nil, err
		}
		domains = append(domains, strings.ToLower(strings.TrimSpace(domain)))
	}
	return domains, rows.Err()
}

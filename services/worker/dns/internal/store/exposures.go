package store

import (
	"context"
	"database/sql"
	"strings"
)

// LoadExposedNames le os nomes que o backend expos na malha (tabela
// mesh_exposures, ver services/backend/internal/exposure). O dns-provider
// anuncia-os aos vizinhos como rotas proprias, para aparecerem como
// servicos deste no do outro lado. Sem a tabela (migracao ainda nao
// aplicada) devolve vazio, sem erro.
func LoadExposedNames(ctx context.Context, db *sql.DB) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT fqdn FROM mesh_exposures ORDER BY fqdn`)
	if err != nil {
		if strings.Contains(err.Error(), "mesh_exposures") && strings.Contains(err.Error(), "does not exist") {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, strings.ToLower(strings.TrimSpace(name)))
	}
	return names, rows.Err()
}

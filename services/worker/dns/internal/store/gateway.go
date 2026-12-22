package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// LoadGateway le a URL publica (Pangolin) escolhida no painel como entrada
// deste no (mesh_gateway, ver services/backend/internal/meshtunnel). Sem
// linha ou sem a tabela (migracao ainda nao aplicada) devolve "".
func LoadGateway(ctx context.Context, db *sql.DB) (string, error) {
	var gateway string
	err := db.QueryRowContext(ctx, `SELECT public_url FROM mesh_gateway WHERE id = 1`).Scan(&gateway)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		if strings.Contains(err.Error(), "mesh_gateway") && strings.Contains(err.Error(), "does not exist") {
			return "", nil
		}
		return "", err
	}
	return strings.TrimSpace(gateway), nil
}

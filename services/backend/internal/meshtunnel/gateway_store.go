package meshtunnel

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// Gateway e o recurso Pangolin escolhido como entrada publica deste no.
type Gateway struct {
	AccountID   string `json:"accountId"`
	ResourceID  int    `json:"resourceId"`
	PublicURL   string `json:"publicUrl"`
	LocalDomain string `json:"localDomain"`
	Active      bool   `json:"active"`
}

func loadGateway(ctx context.Context, db *sql.DB) (Gateway, error) {
	gateway := Gateway{LocalDomain: GatewayDomain}
	err := db.QueryRowContext(ctx, `SELECT account_id, resource_id, public_url FROM mesh_gateway WHERE id = 1`).
		Scan(&gateway.AccountID, &gateway.ResourceID, &gateway.PublicURL)
	if errors.Is(err, sql.ErrNoRows) {
		return gateway, nil
	}
	return gateway, err
}

func saveGateway(ctx context.Context, db *sql.DB, accountID string, resourceID int, publicURL string) error {
	_, err := db.ExecContext(ctx, `INSERT INTO mesh_gateway (id, account_id, resource_id, public_url, updated_at)
VALUES (1, $1, $2, $3, CURRENT_TIMESTAMP)
ON CONFLICT (id) DO UPDATE SET account_id = EXCLUDED.account_id, resource_id = EXCLUDED.resource_id,
	public_url = EXCLUDED.public_url, updated_at = CURRENT_TIMESTAMP`, accountID, resourceID, publicURL)
	return err
}

func clearGateway(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `DELETE FROM mesh_gateway`)
	return err
}

// loadExposedNames le os nomes expostos na malha (mesh_exposures); os de
// zona (wildcard) cobrem tambem os subdominios.
func loadExposedNames(ctx context.Context, db *sql.DB) ([]gatewayName, error) {
	rows, err := db.QueryContext(ctx, `SELECT fqdn, wildcard FROM mesh_exposures ORDER BY fqdn`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var names []gatewayName
	for rows.Next() {
		var name gatewayName
		if err := rows.Scan(&name.Name, &name.Subdomains); err != nil {
			return nil, err
		}
		name.Name = strings.ToLower(strings.TrimSpace(name.Name))
		names = append(names, name)
	}
	return names, rows.Err()
}

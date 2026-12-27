// Package entrances gera os sites do nginx por onde os outros Bindnets e os celulares
// entram neste no: o canal direto na rede e o gateway reverso pelo Pangolin.
package entrances

import (
	"context"
	"database/sql"
	"errors"
)

// Gateway e o recurso Pangolin escolhido como entrada publica deste no.
type Gateway struct {
	AccountID   string `json:"accountId"`
	ResourceID  int    `json:"resourceId"`
	PublicURL   string `json:"publicUrl"`
	LocalDomain string `json:"localDomain"`
	Active      bool   `json:"active"`
}

func LoadGateway(ctx context.Context, db *sql.DB) (Gateway, error) {
	gateway := Gateway{LocalDomain: GatewayDomain}
	err := db.QueryRowContext(ctx, `SELECT account_id, resource_id, public_url FROM mesh_gateway WHERE id = 1`).
		Scan(&gateway.AccountID, &gateway.ResourceID, &gateway.PublicURL)
	if errors.Is(err, sql.ErrNoRows) {
		return gateway, nil
	}
	return gateway, err
}

func SaveGateway(ctx context.Context, db *sql.DB, accountID string, resourceID int, publicURL string) error {
	_, err := db.ExecContext(ctx, `INSERT INTO mesh_gateway (id, account_id, resource_id, public_url, updated_at)
VALUES (1, $1, $2, $3, CURRENT_TIMESTAMP)
ON CONFLICT (id) DO UPDATE SET account_id = EXCLUDED.account_id, resource_id = EXCLUDED.resource_id,
	public_url = EXCLUDED.public_url, updated_at = CURRENT_TIMESTAMP`, accountID, resourceID, publicURL)
	return err
}

func ClearGateway(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `DELETE FROM mesh_gateway`)
	return err
}

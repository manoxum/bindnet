package mailbox

import (
	"context"
	"database/sql"
)

func SetMeshVisible(ctx context.Context, db *sql.DB, pairingID string, visible bool) error {
	_, err := db.ExecContext(ctx, `INSERT INTO phone_mesh_visibility (pairing_id, visible) VALUES ($1, $2)
		ON CONFLICT (pairing_id) DO UPDATE SET visible = EXCLUDED.visible`, pairingID, visible)
	return err
}

func MeshVisible(ctx context.Context, db *sql.DB, pairingID string) bool {
	var visible bool
	err := db.QueryRowContext(ctx, `SELECT visible FROM phone_mesh_visibility WHERE pairing_id = $1`, pairingID).Scan(&visible)
	return err == nil && visible
}

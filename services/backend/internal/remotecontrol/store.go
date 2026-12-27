package remotecontrol

import (
	"context"
	"database/sql"
)

func loadAll(ctx context.Context, db *sql.DB, table string) (map[string]Grant, error) {
	rows, err := db.QueryContext(ctx, `SELECT pairing_id::text, grant_id, state, mode, minutes, screen, expires_at, notice,
		enabled, side, position, cell_x, cell_y, clipboard, adb_serial, pointer_speed, screen_cells FROM `+table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	all := map[string]Grant{}
	for rows.Next() {
		var pairingID string
		var g Grant
		if err := rows.Scan(&pairingID, &g.ID, &g.State, &g.Mode, &g.Minutes, &g.Screen, &g.ExpiresAt, &g.Notice,
			&g.Enabled, &g.Side, &g.Position, &g.X, &g.Y, &g.Clipboard, &g.ADBSerial, &g.PointerSpeed, &g.Screens); err != nil {
			return nil, err
		}
		all[pairingID] = g
	}
	return all, rows.Err()
}

func save(ctx context.Context, db *sql.DB, table, pairingID string, g Grant) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO `+table+` (pairing_id, grant_id, state, mode, minutes, screen, expires_at, notice,
			enabled, side, position, clipboard, adb_serial, cell_x, cell_y, pointer_speed, screen_cells, updated_at)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, CURRENT_TIMESTAMP)
		ON CONFLICT (pairing_id) DO UPDATE SET grant_id = EXCLUDED.grant_id, state = EXCLUDED.state, mode = EXCLUDED.mode,
			minutes = EXCLUDED.minutes, screen = EXCLUDED.screen, expires_at = EXCLUDED.expires_at, notice = EXCLUDED.notice, enabled = EXCLUDED.enabled,
			side = EXCLUDED.side, position = EXCLUDED.position, clipboard = EXCLUDED.clipboard,
			adb_serial = EXCLUDED.adb_serial, cell_x = EXCLUDED.cell_x, cell_y = EXCLUDED.cell_y, pointer_speed = EXCLUDED.pointer_speed, screen_cells = EXCLUDED.screen_cells, updated_at = CURRENT_TIMESTAMP`,
		pairingID, g.ID, g.State, g.Mode, g.Minutes, g.Screen, g.ExpiresAt, g.Notice, g.Enabled, g.Side, g.Position, g.Clipboard, g.ADBSerial, g.X, g.Y, g.PointerSpeed, g.Screens)
	return err
}

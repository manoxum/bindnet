package store

import (
	"context"
	"database/sql"

	"bindnet/backend/internal/vpn/policies"
)

// DeviceOverrides devolve a politica propria de cada MAC (sobrepoe o padrao).
func DeviceOverrides(ctx context.Context, db *sql.DB) (map[string]policies.Policy, error) {
	rows, err := db.QueryContext(ctx, `SELECT mac, policy FROM hotspot_device_vpn`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]policies.Policy{}
	for rows.Next() {
		var mac, raw string
		if err := rows.Scan(&mac, &raw); err != nil {
			return nil, err
		}
		out[mac] = policies.Parse(raw)
	}
	return out, rows.Err()
}

func SaveOverride(ctx context.Context, db *sql.DB, mac string, p policies.Policy) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO hotspot_device_vpn (mac, policy, updated_at) VALUES ($1, $2, CURRENT_TIMESTAMP)
		ON CONFLICT (mac) DO UPDATE SET policy = EXCLUDED.policy, updated_at = CURRENT_TIMESTAMP`, mac, policies.Encode(p))
	return err
}

func DeleteOverride(ctx context.Context, db *sql.DB, mac string) error {
	_, err := db.ExecContext(ctx, `DELETE FROM hotspot_device_vpn WHERE mac = $1`, mac)
	return err
}

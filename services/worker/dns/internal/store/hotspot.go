package store

import (
	"context"
	"database/sql"
	"strings"
)

func LoadHotspotGateway(ctx context.Context, db *sql.DB, fallback string) (string, error) {
	var value string
	err := db.QueryRowContext(ctx, `SELECT value FROM hotspot_config WHERE key = 'HOTSPOT_GATEWAY'`).Scan(&value)
	if err == sql.ErrNoRows {
		return fallback, nil
	}
	if err != nil {
		return "", err
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback, nil
	}
	return value, nil
}

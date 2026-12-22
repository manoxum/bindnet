package exposure

import (
	"context"
	"database/sql"
)

const (
	SourceManual = "manual"
	SourceAuto   = "auto"
)

// Exposure e um servico local publicado na malha com outro nome.
type Exposure struct {
	FQDN      string `json:"fqdn"`
	Service   string `json:"service"`
	Source    string `json:"source"`
	CreatedAt string `json:"createdAt"`
}

func listExposures(ctx context.Context, db *sql.DB) ([]Exposure, error) {
	rows, err := db.QueryContext(ctx, `SELECT fqdn, service, source, created_at FROM mesh_exposures ORDER BY fqdn`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	exposures := []Exposure{}
	for rows.Next() {
		var item Exposure
		if err := rows.Scan(&item.FQDN, &item.Service, &item.Source, &item.CreatedAt); err != nil {
			return nil, err
		}
		exposures = append(exposures, item)
	}
	return exposures, rows.Err()
}

func insertExposure(ctx context.Context, db *sql.DB, item Exposure) error {
	_, err := db.ExecContext(ctx, `INSERT INTO mesh_exposures (fqdn, service, source) VALUES ($1, $2, $3)`, item.FQDN, item.Service, item.Source)
	return err
}

func deleteExposure(ctx context.Context, db *sql.DB, fqdn string) error {
	_, err := db.ExecContext(ctx, `DELETE FROM mesh_exposures WHERE fqdn = $1`, fqdn)
	return err
}

func autoExposeEnabled(config map[string]string) bool {
	return config["MESH_AUTO_EXPOSE"] == "true"
}

func setAutoExpose(ctx context.Context, db *sql.DB, enabled bool) error {
	value := "false"
	if enabled {
		value = "true"
	}
	_, err := db.ExecContext(ctx, `
		INSERT INTO dns_config (key, value, updated_at) VALUES ('MESH_AUTO_EXPOSE', $1, now())
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = EXCLUDED.updated_at
	`, value)
	return err
}

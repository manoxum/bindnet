package snx

import (
	"context"
	"database/sql"
)

// Access e quem pode chegar a rede interna.
type Access struct {
	Host bool     `json:"host"` // este computador
	MACs []string `json:"macs"` // dispositivos do hotspot
}

// Store le o acesso guardado.
func Store(db *sql.DB) func(context.Context) (Access, error) {
	return func(ctx context.Context) (Access, error) {
		access := Access{MACs: []string{}}
		err := db.QueryRowContext(ctx, `SELECT host FROM snx_settings WHERE id = 1`).Scan(&access.Host)
		if err != nil && err != sql.ErrNoRows {
			return access, err
		}
		rows, err := db.QueryContext(ctx, `SELECT mac FROM snx_access ORDER BY mac`)
		if err != nil {
			return access, err
		}
		defer rows.Close()
		for rows.Next() {
			var mac string
			if err := rows.Scan(&mac); err != nil {
				return access, err
			}
			access.MACs = append(access.MACs, mac)
		}
		return access, rows.Err()
	}
}

func saveAccess(ctx context.Context, db *sql.DB, access Access) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO snx_settings (id, host, updated_at) VALUES (1, $1, CURRENT_TIMESTAMP)
		ON CONFLICT (id) DO UPDATE SET host = EXCLUDED.host, updated_at = CURRENT_TIMESTAMP`, access.Host); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM snx_access`); err != nil {
		return err
	}
	for _, mac := range access.MACs {
		if _, err := tx.ExecContext(ctx, `INSERT INTO snx_access (mac) VALUES ($1) ON CONFLICT (mac) DO NOTHING`, mac); err != nil {
			return err
		}
	}
	return tx.Commit()
}

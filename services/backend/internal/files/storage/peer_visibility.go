package storage

import (
	"context"
	"database/sql"
)

func SetPeerVisible(ctx context.Context, db *sql.DB, id string, visible bool) error {
	res, err := db.ExecContext(ctx, `UPDATE shared_files SET peer_visible = $2 WHERE id::text = $1`, id, visible)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// ListPeerVisible e o que os pares ativos veem deste no.
func ListPeerVisible(ctx context.Context, db *sql.DB) ([]File, error) {
	rows, err := db.QueryContext(ctx, `SELECT `+FileColumns+` FROM shared_files WHERE peer_visible ORDER BY created_at DESC LIMIT 500`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []File{}
	for rows.Next() {
		f, err := ScanFile(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, f)
	}
	return list, rows.Err()
}

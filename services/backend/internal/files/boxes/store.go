package boxes

import (
	"context"
	"database/sql"
	"time"
)

type DropBox struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	ExpiresAt  time.Time `json:"expiresAt"`
	Files      int       `json:"files"`
	PublicLink bool      `json:"publicLink"`
	PublicURL  string    `json:"publicUrl,omitempty"`
	// HostFolder: pasta (relativa a pasta do host) para onde os ficheiros
	// recebidos sao copiados; "" = so no painel, "." = a propria raiz.
	HostFolder string `json:"hostFolder"`
}

func activeBox(ctx context.Context, db *sql.DB, id string) (DropBox, error) {
	var box DropBox
	err := db.QueryRowContext(ctx, `
		SELECT b.id, b.name, b.expires_at, (SELECT count(*) FROM shared_files f WHERE f.box_id = b.id), b.public_link, b.host_folder
		FROM file_drop_boxes b WHERE b.id = $1 AND b.expires_at > CURRENT_TIMESTAMP`, id).
		Scan(&box.ID, &box.Name, &box.ExpiresAt, &box.Files, &box.PublicLink, &box.HostFolder)
	return box, err
}

func listBoxes(ctx context.Context, db *sql.DB) ([]DropBox, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT b.id, b.name, b.expires_at, (SELECT count(*) FROM shared_files f WHERE f.box_id = b.id), b.public_link, b.host_folder
		FROM file_drop_boxes b WHERE b.expires_at > CURRENT_TIMESTAMP ORDER BY b.created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	boxes := []DropBox{}
	for rows.Next() {
		var box DropBox
		if err := rows.Scan(&box.ID, &box.Name, &box.ExpiresAt, &box.Files, &box.PublicLink, &box.HostFolder); err != nil {
			return nil, err
		}
		boxes = append(boxes, box)
	}
	return boxes, rows.Err()
}

// Package files implementa a partilha de ficheiros na rede local: o
// conteudo vive no MinIO do stack, os metadados no Postgres. O painel
// envia e gere; links publicos (token) descarregam sem login, e caixas de
// rececao temporarias deixam um telemovel enviar ficheiros sem login.
package files

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"time"
)

type File struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	SizeBytes   int64  `json:"sizeBytes"`
	ContentType string `json:"contentType"`
	ShareToken  string `json:"shareToken"`
	BoxID       string `json:"boxId,omitempty"`
	Downloads   int    `json:"downloads"`
	// PeerVisible: os Bindnets emparelhados ativos veem e podem copiar este ficheiro.
	PeerVisible bool `json:"peerVisible"`
	// PublicLink: disponivel pelo link do gateway (Pangolin); PublicURL so existe com o gateway configurado.
	PublicLink bool      `json:"publicLink"`
	PublicURL  string    `json:"publicUrl,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
	objectKey  string
}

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

const fileColumns = `id, name, size_bytes, content_type, coalesce(share_token, ''), box_id, downloads, created_at, object_key, peer_visible, public_link`

func scanFile(row interface{ Scan(...any) error }) (File, error) {
	var f File
	err := row.Scan(&f.ID, &f.Name, &f.SizeBytes, &f.ContentType, &f.ShareToken, &f.BoxID, &f.Downloads, &f.CreatedAt, &f.objectKey, &f.PeerVisible, &f.PublicLink)
	return f, err
}

func listFiles(ctx context.Context, db *sql.DB, boxID string, onlyBox bool) ([]File, error) {
	query := `SELECT ` + fileColumns + ` FROM shared_files ORDER BY created_at DESC`
	args := []any{}
	if onlyBox {
		query = `SELECT ` + fileColumns + ` FROM shared_files WHERE box_id = $1 ORDER BY created_at DESC`
		args = append(args, boxID)
	}
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	files := []File{}
	for rows.Next() {
		f, err := scanFile(rows)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	return files, rows.Err()
}

func fileByID(ctx context.Context, db *sql.DB, id string) (File, error) {
	return scanFile(db.QueryRowContext(ctx, `SELECT `+fileColumns+` FROM shared_files WHERE id::text = $1`, id))
}

func fileByToken(ctx context.Context, db *sql.DB, token string) (File, error) {
	return scanFile(db.QueryRowContext(ctx, `SELECT `+fileColumns+` FROM shared_files WHERE share_token = $1`, token))
}

func insertFile(ctx context.Context, db *sql.DB, f File) (File, error) {
	return scanFile(db.QueryRowContext(ctx, `
		INSERT INTO shared_files (name, size_bytes, content_type, object_key, share_token, box_id)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING `+fileColumns,
		f.Name, f.SizeBytes, f.ContentType, f.objectKey, newToken(), f.BoxID))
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

// newToken gera 24 bytes aleatorios (48 hex): impossivel de adivinhar.
func newToken() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

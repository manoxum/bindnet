// Package storage guarda os ficheiros partilhados: conteudo em disco e metadados
// e historico no Postgres.
package storage

import (
	"context"
	"database/sql"
	"time"

	"bindnet/backend/internal/files/naming"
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
	// objectKey: chave no disco, nunca sai em JSON.
	ObjectKey string `json:"-"`
}

const FileColumns = `id, name, size_bytes, content_type, coalesce(share_token, ''), box_id, downloads, created_at, object_key, peer_visible, public_link`

func ScanFile(row interface{ Scan(...any) error }) (File, error) {
	var f File
	err := row.Scan(&f.ID, &f.Name, &f.SizeBytes, &f.ContentType, &f.ShareToken, &f.BoxID, &f.Downloads, &f.CreatedAt, &f.ObjectKey, &f.PeerVisible, &f.PublicLink)
	return f, err
}

func ListFiles(ctx context.Context, db *sql.DB, boxID string, onlyBox bool) ([]File, error) {
	query := `SELECT ` + FileColumns + ` FROM shared_files ORDER BY created_at DESC`
	args := []any{}
	if onlyBox {
		query = `SELECT ` + FileColumns + ` FROM shared_files WHERE box_id = $1 ORDER BY created_at DESC`
		args = append(args, boxID)
	}
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	files := []File{}
	for rows.Next() {
		f, err := ScanFile(rows)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	return files, rows.Err()
}

func FileByID(ctx context.Context, db *sql.DB, id string) (File, error) {
	return ScanFile(db.QueryRowContext(ctx, `SELECT `+FileColumns+` FROM shared_files WHERE id::text = $1`, id))
}

func FileByToken(ctx context.Context, db *sql.DB, token string) (File, error) {
	return ScanFile(db.QueryRowContext(ctx, `SELECT `+FileColumns+` FROM shared_files WHERE share_token = $1`, token))
}

func InsertFile(ctx context.Context, db *sql.DB, f File) (File, error) {
	return ScanFile(db.QueryRowContext(ctx, `
		INSERT INTO shared_files (name, size_bytes, content_type, object_key, share_token, box_id)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING `+FileColumns,
		f.Name, f.SizeBytes, f.ContentType, f.ObjectKey, naming.NewToken(), f.BoxID))
}

package files

import (
	"context"
	"database/sql"
	"time"
)

// Estados de um ficheiro recebido de outro Bindnet.
const (
	inboxPending  = "pending"
	inboxAccepted = "accepted"
)

// Limites do que um par pode deixar pendente (o recetor ainda nao aceitou).
const (
	maxInboxPerPairing = 20
	maxInboxBytes      = 1 << 30
)

// Received e um ficheiro que um par enviou e que espera a aceitacao (ou ja
// foi aceite e passou para a lista de ficheiros).
type Received struct {
	ID          string    `json:"id"`
	PairingID   string    `json:"pairingId"`
	PeerName    string    `json:"peerName"`
	Name        string    `json:"name"`
	SizeBytes   int64     `json:"sizeBytes"`
	ContentType string    `json:"contentType"`
	State       string    `json:"state"`
	CreatedAt   time.Time `json:"createdAt"`
	objectKey   string
}

const receivedColumns = `id::text, pairing_id, peer_name, name, size_bytes, content_type, state, created_at, object_key`

func scanReceived(row interface{ Scan(...any) error }) (Received, error) {
	var r Received
	err := row.Scan(&r.ID, &r.PairingID, &r.PeerName, &r.Name, &r.SizeBytes, &r.ContentType, &r.State, &r.CreatedAt, &r.objectKey)
	return r, err
}

func listReceived(ctx context.Context, db *sql.DB) ([]Received, error) {
	rows, err := db.QueryContext(ctx, `SELECT `+receivedColumns+` FROM peer_files_in ORDER BY created_at DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Received{}
	for rows.Next() {
		r, err := scanReceived(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, r)
	}
	return list, rows.Err()
}

func receivedByID(ctx context.Context, db *sql.DB, id string) (Received, error) {
	return scanReceived(db.QueryRowContext(ctx, `SELECT `+receivedColumns+` FROM peer_files_in WHERE id::text = $1`, id))
}

// pendingUsage devolve quantos ficheiros e bytes este par ja deixou pendentes.
func pendingUsage(ctx context.Context, db *sql.DB, pairingID string) (count int, total int64, err error) {
	err = db.QueryRowContext(ctx, `SELECT count(*), coalesce(sum(size_bytes), 0) FROM peer_files_in WHERE pairing_id = $1 AND state = $2`, pairingID, inboxPending).Scan(&count, &total)
	return
}

func insertReceived(ctx context.Context, db *sql.DB, r Received) (Received, error) {
	return scanReceived(db.QueryRowContext(ctx, `
		INSERT INTO peer_files_in (pairing_id, peer_name, name, size_bytes, content_type, object_key, state)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING `+receivedColumns,
		r.PairingID, r.PeerName, r.Name, r.SizeBytes, r.ContentType, r.objectKey, inboxPending))
}

func setPeerVisible(ctx context.Context, db *sql.DB, id string, visible bool) error {
	res, err := db.ExecContext(ctx, `UPDATE shared_files SET peer_visible = $2 WHERE id::text = $1`, id, visible)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// listPeerVisible e o que os pares ativos veem deste no.
func listPeerVisible(ctx context.Context, db *sql.DB) ([]File, error) {
	rows, err := db.QueryContext(ctx, `SELECT `+fileColumns+` FROM shared_files WHERE peer_visible ORDER BY created_at DESC LIMIT 500`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []File{}
	for rows.Next() {
		f, err := scanFile(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, f)
	}
	return list, rows.Err()
}

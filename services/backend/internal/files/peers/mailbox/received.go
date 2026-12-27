package mailbox

import (
	"context"
	"database/sql"
	"time"
)

// Estados de um ficheiro recebido de outro Bindnet.
const (
	InboxPending  = "pending"
	InboxAccepted = "accepted"
)

// Limites do que um par pode deixar pendente (o recetor ainda nao aceitou).
const (
	MaxInboxPerPairing = 20
	MaxInboxBytes      = 1 << 30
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
	// objectKey: chave no disco, nunca sai em JSON.
	ObjectKey string `json:"-"`
}

const receivedColumns = `id::text, pairing_id, peer_name, name, size_bytes, content_type, state, created_at, object_key`

func scanReceived(row interface{ Scan(...any) error }) (Received, error) {
	var r Received
	err := row.Scan(&r.ID, &r.PairingID, &r.PeerName, &r.Name, &r.SizeBytes, &r.ContentType, &r.State, &r.CreatedAt, &r.ObjectKey)
	return r, err
}

func ListReceived(ctx context.Context, db *sql.DB) ([]Received, error) {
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

func ReceivedByID(ctx context.Context, db *sql.DB, id string) (Received, error) {
	return scanReceived(db.QueryRowContext(ctx, `SELECT `+receivedColumns+` FROM peer_files_in WHERE id::text = $1`, id))
}

// PendingUsage devolve quantos ficheiros e bytes este par ja deixou pendentes.
func PendingUsage(ctx context.Context, db *sql.DB, pairingID string) (count int, total int64, err error) {
	err = db.QueryRowContext(ctx, `SELECT count(*), coalesce(sum(size_bytes), 0) FROM peer_files_in WHERE pairing_id = $1 AND state = $2`, pairingID, InboxPending).Scan(&count, &total)
	return
}

func InsertReceived(ctx context.Context, db *sql.DB, r Received) (Received, error) {
	return scanReceived(db.QueryRowContext(ctx, `
		INSERT INTO peer_files_in (pairing_id, peer_name, name, size_bytes, content_type, object_key, state)
		VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING `+receivedColumns,
		r.PairingID, r.PeerName, r.Name, r.SizeBytes, r.ContentType, r.ObjectKey, InboxPending))
}

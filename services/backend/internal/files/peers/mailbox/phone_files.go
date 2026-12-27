package mailbox

import (
	"context"
	"database/sql"
	"errors"
	"log"

	"bindnet/backend/internal/files/storage"
)

// PhoneFile e um ficheiro que um celular pode vir buscar: enviado so a ele
// (Sent) ou visivel para todos os pares.
type PhoneFile struct {
	storage.File
	Sent bool `json:"sent"`
	// Fetched: o celular ja o descarregou.
	Fetched bool `json:"fetched"`
	// From: no da malha que o enviou; vazio quando foi o dono, no painel.
	From string `json:"from,omitempty"`
}

// scanMore junta destinos aos de ScanFile, para as colunas a seguir a FileColumns.
type scanMore struct {
	rows  *sql.Rows
	extra []any
}

func (s scanMore) Scan(dest ...any) error { return s.rows.Scan(append(dest, s.extra...)...) }

func ListForPhone(ctx context.Context, db *sql.DB, pairingID string) ([]PhoneFile, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT `+storage.FileColumns+`, o.file_id IS NOT NULL, o.fetched_at IS NOT NULL, coalesce(o.from_name, '')
		FROM shared_files LEFT JOIN phone_files_out o ON o.file_id = shared_files.id AND o.pairing_id = $1
		WHERE peer_visible OR o.file_id IS NOT NULL
		ORDER BY coalesce(o.sent_at, created_at) DESC LIMIT 200`, pairingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []PhoneFile{}
	for rows.Next() {
		var f PhoneFile
		if f.File, err = storage.ScanFile(scanMore{rows, []any{&f.Sent, &f.Fetched, &f.From}}); err != nil {
			return nil, err
		}
		f.ShareToken, f.BoxID = "", "" // o link e as caixas sao do painel
		list = append(list, f)
	}
	return list, rows.Err()
}

// QueueForPhone deixa o ficheiro a espera do celular; repetir volta a marca-lo como novo.
func QueueForPhone(ctx context.Context, db *sql.DB, pairingID, fileID string, from Sender) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO phone_files_out (pairing_id, file_id, from_pairing, from_name) VALUES ($1, $2::uuid, $3, $4)
		ON CONFLICT (pairing_id, file_id) DO UPDATE SET sent_at = CURRENT_TIMESTAMP, fetched_at = NULL`, pairingID, fileID, from.PairingID, from.Name)
	return err
}

func SentToPhone(ctx context.Context, db *sql.DB, pairingID, fileID string) bool {
	var sent bool
	err := db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM phone_files_out WHERE pairing_id = $1 AND file_id::text = $2)`, pairingID, fileID).Scan(&sent)
	return err == nil && sent
}

func MarkFetched(ctx context.Context, db *sql.DB, pairingID, fileID string) {
	_, err := db.ExecContext(ctx, `UPDATE phone_files_out SET fetched_at = CURRENT_TIMESTAMP WHERE pairing_id = $1 AND file_id::text = $2`, pairingID, fileID)
	if err != nil {
		log.Printf("[backend] ficheiros: falha ao marcar %s como recebido pelo celular: %v", fileID, err)
	}
}

// Sender identifica o no da malha de onde veio um ficheiro para um celular;
// vazio quando foi o dono, no painel.
type Sender struct{ PairingID, Name string }

var errPhoneFull = errors.New("esse celular tem ficheiros demais por receber")

// PhoneHasRoom aplica por remetente os limites da caixa entre computadores.
func PhoneHasRoom(ctx context.Context, db *sql.DB, phoneID, fromID string, size int64) error {
	var count int
	var total int64
	err := db.QueryRowContext(ctx, `SELECT count(*), coalesce(sum(f.size_bytes), 0) FROM phone_files_out o JOIN shared_files f ON f.id = o.file_id
		WHERE o.pairing_id = $1 AND o.from_pairing = $2 AND o.fetched_at IS NULL`, phoneID, fromID).Scan(&count, &total)
	if err == nil && (count >= MaxInboxPerPairing || total+size > MaxInboxBytes) {
		return errPhoneFull
	}
	return err
}

package store

import (
	"context"
	"database/sql"
	"time"

	"bindnet/backend/internal/pairing/model"
)

// setState muda so o estado (e o erro), sem tocar no resto.
func SetState(ctx context.Context, db *sql.DB, id, state, lastError string) error {
	_, err := db.ExecContext(ctx, `UPDATE mesh_pairings SET state = $2, last_error = $3, updated_at = CURRENT_TIMESTAMP WHERE id = $1::uuid`, id, state, lastError)
	return err
}

func Delete(ctx context.Context, db *sql.DB, id string) error {
	_, err := db.ExecContext(ctx, `DELETE FROM mesh_pairings WHERE id = $1::uuid`, id)
	return err
}

func CountPendingIn(ctx context.Context, db *sql.DB) (int, error) {
	var count int
	err := db.QueryRowContext(ctx, `SELECT count(*) FROM mesh_pairings WHERE state = $1`, model.StatePendingIn).Scan(&count)
	return count, err
}

// supersedePending remove os registos antigos do mesmo no que ja nao valem
// (pendentes, recusados, cancelados ou revogados): um pedido novo do mesmo
// fingerprint substitui-os, para o no nao aparecer duas vezes na lista. O
// emparelhamento ativo nunca e tocado.
func SupersedePending(ctx context.Context, db *sql.DB, fingerprint string) error {
	_, err := db.ExecContext(ctx, `DELETE FROM mesh_pairings WHERE peer_fingerprint = $1 AND state <> $2`, fingerprint, model.StateActive)
	return err
}

// dropStale apaga os outros registos inativos do mesmo no quando um
// emparelhamento passa a ativo (ex.: um recusado antigo que sobrou).
func DropStale(ctx context.Context, db *sql.DB, fingerprint, keepID string) {
	_, _ = db.ExecContext(ctx, `DELETE FROM mesh_pairings WHERE peer_fingerprint = $1 AND id <> $2::uuid AND state <> $3`, fingerprint, keepID, model.StateActive)
}

func TouchContact(ctx context.Context, db *sql.DB, id string, contactErr error) {
	if contactErr != nil {
		_, _ = db.ExecContext(ctx, `UPDATE mesh_pairings SET last_error = $2 WHERE id = $1::uuid`, id, contactErr.Error())
		return
	}
	_, _ = db.ExecContext(ctx, `UPDATE mesh_pairings SET last_error = '', last_contact_at = $2 WHERE id = $1::uuid`, id, time.Now())
}

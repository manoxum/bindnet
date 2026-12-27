package archive

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// Snapshot e o conteudo (antes de cifrar) de uma copia.
type Snapshot struct {
	Format    int                        `json:"format"`
	CreatedAt time.Time                  `json:"createdAt"`
	Schema    string                     `json:"schema"`
	Tables    map[string]json.RawMessage `json:"tables"`
}

const snapshotFormat = 1

// schemaVersion e a ultima migracao Prisma aplicada; os nomes comecam pela
// data, por isso a ordem lexicografica e a cronologica.
func schemaVersion(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}) (string, error) {
	var name sql.NullString
	err := q.QueryRowContext(ctx, `SELECT max(migration_name) FROM _prisma_migrations WHERE finished_at IS NOT NULL`).Scan(&name)
	return name.String, err
}

// Export le as tabelas da lista numa unica transacao so de leitura
// (vista consistente).
func Export(ctx context.Context, db *sql.DB) (Snapshot, error) {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return Snapshot{}, err
	}
	defer tx.Rollback()
	snap := Snapshot{Format: snapshotFormat, CreatedAt: time.Now().UTC(), Tables: map[string]json.RawMessage{}}
	if snap.Schema, err = schemaVersion(ctx, tx); err != nil {
		return Snapshot{}, fmt.Errorf("versao do schema: %w", err)
	}
	for _, t := range tables {
		query := `SELECT coalesce(json_agg(t), '[]') FROM ` + t.name + ` t`
		if t.where != "" {
			query += ` WHERE ` + t.where
		}
		var rows []byte
		if err := tx.QueryRowContext(ctx, query).Scan(&rows); err != nil {
			return Snapshot{}, fmt.Errorf("tabela %s: %w", t.name, err)
		}
		snap.Tables[t.name] = rows
	}
	return snap, nil
}

package backup

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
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

// Restore substitui o conteudo das tabelas da lista pelo da copia, numa
// unica transacao: ou tudo, ou nada. Recusa copias de um schema mais novo
// do que o que esta a correr.
func Restore(ctx context.Context, db *sql.DB, snap Snapshot) error {
	if snap.Format != snapshotFormat {
		return fmt.Errorf("formato de copia %d nao suportado", snap.Format)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	current, err := schemaVersion(ctx, tx)
	if err != nil {
		return err
	}
	if snap.Schema > current {
		return fmt.Errorf("a copia vem de uma versao mais nova do Bindnet (%s > %s): atualize primeiro", snap.Schema, current)
	}
	names := make([]string, 0, len(tables))
	for _, t := range tables {
		names = append(names, t.name)
	}
	if _, err := tx.ExecContext(ctx, `TRUNCATE `+strings.Join(names, ", ")); err != nil {
		return fmt.Errorf("limpar tabelas: %w", err)
	}
	for _, t := range tables {
		rows, ok := snap.Tables[t.name]
		if !ok || len(rows) == 0 || string(rows) == "[]" {
			continue
		}
		if err := restoreTable(ctx, tx, t.name, rows); err != nil {
			return fmt.Errorf("tabela %s: %w", t.name, err)
		}
	}
	for _, stmt := range postRestore {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// restoreTable insere so as colunas que existem na copia E na tabela atual:
// colunas novas (migracoes posteriores a copia) ficam com o default.
func restoreTable(ctx context.Context, tx *sql.Tx, name string, rows []byte) error {
	var sample []map[string]json.RawMessage
	if err := json.Unmarshal(rows, &sample); err != nil {
		return err
	}
	inBackup := map[string]bool{}
	for _, row := range sample {
		for column := range row {
			inBackup[column] = true
		}
	}
	columns, err := tableColumns(ctx, tx, name)
	if err != nil {
		return err
	}
	shared := []string{}
	for _, c := range columns {
		if inBackup[c] {
			shared = append(shared, `"`+c+`"`)
		}
	}
	if len(shared) == 0 {
		return errors.New("nenhuma coluna em comum")
	}
	list := strings.Join(shared, ", ")
	if _, err := tx.ExecContext(ctx, `INSERT INTO `+name+` (`+list+`) SELECT `+list+` FROM json_populate_recordset(NULL::`+name+`, $1::json)`, string(rows)); err != nil {
		return err
	}
	return resetSequences(ctx, tx, name, columns)
}

// resetSequences poe as sequencias (serial/identity) depois do maior id
// restaurado, para os proximos INSERT nao colidirem.
func resetSequences(ctx context.Context, tx *sql.Tx, name string, columns []string) error {
	for _, column := range columns {
		var sequence sql.NullString
		if err := tx.QueryRowContext(ctx, `SELECT pg_get_serial_sequence($1, $2)`, name, column).Scan(&sequence); err != nil {
			return err
		}
		if !sequence.Valid {
			continue
		}
		query := `SELECT setval($1, coalesce((SELECT max("` + column + `") FROM ` + name + `), 0) + 1, false)`
		if _, err := tx.ExecContext(ctx, query, sequence.String); err != nil {
			return err
		}
	}
	return nil
}

func tableColumns(ctx context.Context, tx *sql.Tx, name string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT column_name FROM information_schema.columns
		WHERE table_schema = current_schema() AND table_name = $1 ORDER BY ordinal_position`, name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var columns []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		columns = append(columns, c)
	}
	return columns, rows.Err()
}

package archive

import (
	"context"
	"database/sql"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Integracao contra um Postgres com todas as migracoes aplicadas. Variavel
// propria (BINDNET_BACKUP_TEST_DATABASE_URL), nunca o banco do stack nem o
// dos outros testes: o restauro faz TRUNCATE de ~45 tabelas e repoe
// linhas, o que interfere com testes de outros pacotes em paralelo.
func TestExportRestoreRoundTrip(t *testing.T) {
	dsn := os.Getenv("BINDNET_BACKUP_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("BINDNET_BACKUP_TEST_DATABASE_URL nao definido")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	mustExec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	mustExec(`DELETE FROM monitor_events`)
	mustExec(`DELETE FROM monitor_targets`)
	mustExec(`INSERT INTO panel_config (key, value) VALUES ('BACKUP_TEST', 'antes') ON CONFLICT (key) DO UPDATE SET value = 'antes'`)
	mustExec(`INSERT INTO monitor_targets (name, kind, target) VALUES ('Teste', 'http', 'https://exemplo')`)
	mustExec(`INSERT INTO monitor_events (target_id, status) SELECT id, 'up' FROM monitor_targets LIMIT 1`)

	snap, err := Export(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	data, err := Seal("frase-passe-de-teste", snap)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(`UPDATE panel_config SET value = 'depois' WHERE key = 'BACKUP_TEST'`)
	mustExec(`DELETE FROM monitor_targets`)

	opened, err := Open("frase-passe-de-teste", data)
	if err != nil {
		t.Fatal(err)
	}
	if err := Restore(ctx, db, opened); err != nil {
		t.Fatal(err)
	}
	var value string
	if err := db.QueryRowContext(ctx, `SELECT value FROM panel_config WHERE key = 'BACKUP_TEST'`).Scan(&value); err != nil || value != "antes" {
		t.Fatalf("panel_config = %q, %v", value, err)
	}
	var targets, events int
	_ = db.QueryRowContext(ctx, `SELECT count(*) FROM monitor_targets`).Scan(&targets)
	_ = db.QueryRowContext(ctx, `SELECT count(*) FROM monitor_events`).Scan(&events)
	if targets != 1 || events != 1 {
		t.Fatalf("targets=%d events=%d (eventos nao entram na copia e nao podem ser apagados)", targets, events)
	}
	// Copia de um schema mais novo e recusada.
	opened.Schema = "99999999999999_futuro"
	if err := Restore(ctx, db, opened); err == nil {
		t.Fatal("schema mais novo deve ser recusado")
	}
}

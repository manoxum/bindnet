// Package pangolintest da apoio aos testes dos subdominios Pangolin.
package pangolintest

import (
	"context"
	"database/sql"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"bindnet/backend/internal/workerapi"
)

// Audit regista os eventos sem os enviar.
type Audit struct{ events []string }

func (a *Audit) Record(_ context.Context, event, _ string, _ map[string]any) {
	a.events = append(a.events, event)
}

// DB cria uma base em memoria com duas contas e um site gerido.
func DB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	for _, query := range []string{
		`CREATE TABLE pangolin_accounts(id TEXT PRIMARY KEY,name TEXT,api_url TEXT,endpoint TEXT,org_id TEXT,api_key TEXT,updated_at TEXT)`,
		`INSERT INTO pangolin_accounts VALUES('test','Conta A','https://api.pangolin.net','https://app.pangolin.net','org-a','SECRET-A',NULL)`,
		`INSERT INTO pangolin_accounts VALUES('other','Conta B','https://api.pangolin.net','https://app.pangolin.net','org-b','SECRET-B',NULL)`,
		`CREATE TABLE pangolin_account_sites(account_id TEXT,site_id INTEGER,name TEXT,newt_id TEXT,secret TEXT,desired_running BOOLEAN NOT NULL DEFAULT true,UNIQUE(account_id,site_id))`,
		`CREATE TABLE pangolin_account_resources(account_id TEXT,resource_id INTEGER,site_id INTEGER,local_domain TEXT NOT NULL DEFAULT '',UNIQUE(account_id,resource_id))`,
		`INSERT INTO pangolin_account_sites(account_id,site_id,name,newt_id,secret) VALUES('test',7,'Local','newt-id','private-secret')`,
	} {
		if _, err = db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

// Worker finge o worker num socket Unix temporario.
func Worker(t *testing.T, handler http.HandlerFunc) *workerapi.Client {
	t.Helper()
	socket := filepath.Join(t.TempDir(), "worker.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewUnstartedServer(handler)
	server.Listener = listener
	server.Start()
	t.Cleanup(server.Close)
	return workerapi.New(socket)
}

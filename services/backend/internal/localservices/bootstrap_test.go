package localservices

import (
	"context"
	"database/sql"
	"encoding/json"
	"net"
	"net/http"
	"path/filepath"
	"testing"

	"bindnet/backend/internal/workerapi"

	_ "modernc.org/sqlite"
)

func TestBootRetryPreservesCertificatesSitesAndDNSSettings(t *testing.T) {
	root := t.TempDir()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(`CREATE TABLE dns_config(key TEXT,value TEXT); INSERT INTO dns_config VALUES('DNS_LOCAL_TLDS','custom.test'),('DOMAINS','owner.bnet')`); err != nil {
		t.Fatal(err)
	}
	socket := filepath.Join(t.TempDir(), "worker.sock")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != "POST" || r.URL.Path != "/edge/activate" {
			t.Errorf("ação inesperada: %s %s", r.Method, r.URL.Path)
		}
		var config map[string]string
		if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
			t.Error(err)
		}
		if config["DNS_LOCAL_TLDS"] != "custom.test" || config["DOMAINS"] != "owner.bnet" {
			t.Error("DNS do operador alterado")
		}
		if calls == 1 {
			http.Error(w, "nginx-ui iniciando", http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})}
	go server.Serve(listener)
	defer server.Close()
	issued := map[string]int{}
	ensure := func(name string, domains []string) error { issued[name]++; return nil }
	worker := workerapi.New(socket)
	if err := provision(context.Background(), root, db, worker, ensure); err == nil {
		t.Fatal("falha do worker ignorada")
	}
	if err := provision(context.Background(), root, db, worker, ensure); err != nil {
		t.Fatal(err)
	}
	for _, s := range sites {
		if issued[s.name] != 1 {
			t.Fatalf("certificado duplicado: %s", s.name)
		}
	}
}

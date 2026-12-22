package integrationsites

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Corre so com BINDNET_SITES_TEST_DATABASE_URL (base descartavel com as
// migracoes aplicadas).
func TestServiceSaveAdoptShareAndDelete(t *testing.T) {
	url := os.Getenv("BINDNET_SITES_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("BINDNET_SITES_TEST_DATABASE_URL não definido")
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	_, _ = db.Exec(`DELETE FROM integration_sites`)
	var tokenA, tokenB string
	for _, p := range []*string{&tokenA, &tokenB} {
		if err := db.QueryRow(`INSERT INTO integration_tokens (name,prefix,token_hash,expires_at) VALUES ('t','bnet_x',md5(random()::text),now()+interval '1 day') RETURNING id::text`).Scan(p); err != nil {
			t.Fatal(err)
		}
	}
	edge, certs := newFakeEdge(), &fakeCerts{}
	edge.files["loja"] = legacyMarker("pubA") + "\nserver { server_name app.loja.local.com; }\n"
	edge.enabled["loja"] = true
	svc := NewService(db, edge, certs, t.TempDir())

	a := Spec{Ref: "pubA", Domains: []string{"app.loja.local.com"}, Alias: "loja-app", Port: 80, SSL: "bindnet", Wildcard: "*.loja.local.com"}
	site, err := svc.Save(ctx, tokenA, a)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := edge.files["loja"]; ok || !edge.enabled["kxf-puba"] || site.CertName != "kxf-wild-loja-local-com" {
		t.Fatalf("o site antigo devia ser adotado: %v %+v", edge.files, site)
	}
	b := Spec{Ref: "pubB", Domains: []string{"api.loja.local.com"}, Alias: "loja-api", Port: 80, SSL: "bindnet", Wildcard: "*.loja.local.com"}
	if _, err := svc.Save(ctx, tokenA, b); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Save(ctx, tokenB, a); !errors.Is(err, ErrNotOwner) {
		t.Fatalf("outro token não pode mexer no site: %v", err)
	}
	if err := svc.Delete(ctx, tokenA, "pubA"); err != nil {
		t.Fatal(err)
	}
	if len(certs.removed) != 0 {
		t.Fatalf("o curinga ainda é usado por pubB: %v", certs.removed)
	}
	if err := svc.Delete(ctx, tokenA, "pubB"); err != nil {
		t.Fatal(err)
	}
	if len(certs.removed) != 1 || certs.removed[0] != "kxf-wild-loja-local-com" || len(edge.files) != 0 {
		t.Fatalf("depois do último site o curinga sai: %v %v", certs.removed, edge.files)
	}
	var left int
	_ = db.QueryRow(`SELECT count(*) FROM integration_sites`).Scan(&left)
	if left != 0 {
		t.Fatalf("restam %d registos", left)
	}
}

package sites

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"bindnet/backend/internal/cert/authority"
	"bindnet/backend/internal/cert/nginxfiles"
)

// Corre so com BINDNET_SITES_TEST_DATABASE_URL (base descartavel com as
// migracoes aplicadas): emite, reaproveita, renova e remove.
func TestSiteCertificatesLifecycle(t *testing.T) {
	url := os.Getenv("BINDNET_SITES_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("BINDNET_SITES_TEST_DATABASE_URL não definido")
	}
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	nginxfiles.BackendConfigPath = t.TempDir()
	ca, err := authority.LoadOrImportCA(db)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	name := "kxf-testsite"
	_, _ = db.Exec(`DELETE FROM certificates WHERE name = $1`, name)
	certs := NewSiteCertificates(db, ca)
	domains := []string{"app.loja.local.com", "*.loja.local.com"}

	certPath, _, renewed, err := certs.Ensure(ctx, name, domains)
	if err != nil || !renewed || certPath != "/etc/nginx/ssl/kxf-testsite/server.crt" {
		t.Fatalf("primeira emissão: %s %v %v", certPath, renewed, err)
	}
	if _, err := os.Stat(filepath.Join(nginxfiles.BackendConfigPath, "ssl", name, "server.key")); err != nil {
		t.Fatal("chave não gravada")
	}
	if _, _, renewed, err = certs.Ensure(ctx, name, []string{"*.loja.local.com", "app.loja.local.com"}); err != nil || renewed {
		t.Fatalf("mesmos domínios devem reaproveitar: %v %v", renewed, err)
	}
	if _, _, renewed, err = certs.Ensure(ctx, name, []string{"app.loja.local.com"}); err != nil || !renewed {
		t.Fatalf("domínios diferentes devem reemitir: %v %v", renewed, err)
	}
	// Perto do fim: reemite.
	if _, err := db.Exec(`UPDATE certificates SET expires_at = $2 WHERE name = $1 AND revoked_at IS NULL`, name, time.Now().Add(5*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, _, renewed, err = certs.Ensure(ctx, name, []string{"app.loja.local.com"}); err != nil || !renewed {
		t.Fatalf("a menos de 30 dias deve renovar: %v %v", renewed, err)
	}
	var active int
	_ = db.QueryRow(`SELECT count(*) FROM certificates WHERE name = $1 AND revoked_at IS NULL`, name).Scan(&active)
	if active != 1 {
		t.Fatalf("deve restar 1 certificado ativo, há %d", active)
	}
	if err := certs.Remove(ctx, name); err != nil {
		t.Fatal(err)
	}
	_ = db.QueryRow(`SELECT count(*) FROM certificates WHERE name = $1 AND revoked_at IS NULL`, name).Scan(&active)
	if _, err := os.Stat(filepath.Join(nginxfiles.BackendConfigPath, "ssl", name)); active != 0 || !os.IsNotExist(err) {
		t.Fatalf("Remove deve revogar e apagar a pasta (ativos=%d)", active)
	}
}

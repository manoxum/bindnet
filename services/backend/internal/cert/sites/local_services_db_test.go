package sites

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"errors"
	"math/big"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"bindnet/backend/internal/cert/authority"
)

// Corre contra um Postgres descartavel com as migracoes aplicadas:
// BINDNET_TEST_DATABASE_URL=postgres://... go test ./internal/cert/sites/
func TestEnsureLocalServiceCertificateFirstIssueSucceeds(t *testing.T) {
	dsn := os.Getenv("BINDNET_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("BINDNET_TEST_DATABASE_URL nao definido")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "teste CA"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	caCert, _ := x509.ParseCertificate(der)
	ca := &authority.LocalCA{Cert: caCert, Key: key}

	name := "flowcore.xcosta.bnet.com"
	err = EnsureLocalServiceCertificate(db, ca, name, []string{name, "*." + name})
	// O passo final (copia para o nginx-ui) pode falhar fora do stack; o que
	// nao pode acontecer e a primeira emissao devolver sql.ErrNoRows.
	if errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("primeira emissao devolveu sql.ErrNoRows: %v", err)
	}
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM certificates WHERE name=$1`, name).Scan(&count); err != nil || count != 1 {
		t.Fatalf("certificado gravado = %d (%v), esperava 1", count, err)
	}
	t.Logf("resultado da primeira emissao (sync do nginx-ui fora do stack): %v", err)
}

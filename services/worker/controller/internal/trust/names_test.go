package trust

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testCAPEM(t *testing.T, name string) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: name},
		NotBefore: time.Now(), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

func TestRemoteCADoesNotReplaceLocalCA(t *testing.T) {
	legacy := filepath.Join(t.TempDir(), "bindnet-local-ca.crt")
	local, remote := testCAPEM(t, "local"), testCAPEM(t, "remota")
	if err := os.WriteFile(legacy, []byte(local), 0644); err != nil {
		t.Fatal(err)
	}

	if got := caInstallTarget(local, legacy); got.Path != legacy || got.Nickname != caNickname {
		t.Fatalf("reinstalar a CA local mudou o destino: %+v", got)
	}
	got := caInstallTarget(remote, legacy)
	if got.Path == legacy || got.Nickname == caNickname {
		t.Fatalf("CA remota usaria o caminho/apelido da CA local: %+v", got)
	}
	if !strings.HasPrefix(filepath.Base(got.Path), "bindnet-ca-") || !strings.HasSuffix(got.Path, ".crt") {
		t.Fatalf("caminho inesperado para a CA remota: %s", got.Path)
	}
	if again := caInstallTarget(remote, legacy); again != got {
		t.Fatalf("destino da CA remota nao e estavel: %+v != %+v", again, got)
	}
}

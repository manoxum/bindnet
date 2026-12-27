package authority

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"
)

func TestBuildMobileconfigContainsRootPayload(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "Teste <CA>"},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	certPEM := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))

	first, err := buildMobileconfig(certPEM, "Teste <CA>")
	if err != nil {
		t.Fatal(err)
	}
	body := string(first)
	for _, want := range []string{"com.apple.security.root", "Teste &lt;CA&gt;", "<data>"} {
		if !strings.Contains(body, want) {
			t.Fatalf("perfil sem %q", want)
		}
	}
	second, _ := buildMobileconfig(certPEM, "Teste <CA>")
	if string(second) != body {
		t.Fatal("perfil deve ser deterministico para a mesma CA")
	}
	if _, err := buildMobileconfig("lixo", "x"); err == nil {
		t.Fatal("esperava erro com PEM invalido")
	}
}

package sites

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"testing"
	"time"

	"bindnet/backend/internal/cert/authority"
)

func TestSignLeafIsTrustedByTheLocalCA(t *testing.T) {
	caKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	template := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "CA"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(1, 0, 0),
		IsCA: true, BasicConstraintsValid: true, MaxPathLenZero: true, KeyUsage: x509.KeyUsageCertSign}
	der, _ := x509.CreateCertificate(rand.Reader, template, template, &caKey.PublicKey, caKey)
	ca, _ := x509.ParseCertificate(der)
	phone, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	public, _ := x509.MarshalPKIXPublicKey(&phone.PublicKey)

	issued, err := NewSiteCertificates(nil, &authority.LocalCA{Cert: ca, Key: caKey}).SignLeaf(public, "loja.local.com")
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode([]byte(issued))
	leaf, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	roots.AddCert(ca)
	if _, err := leaf.Verify(x509.VerifyOptions{Roots: roots, DNSName: "loja.local.com"}); err != nil {
		t.Fatal(err)
	}
	if !phone.PublicKey.Equal(leaf.PublicKey) || leaf.IsCA {
		t.Fatal("chave ou tipo do certificado errado")
	}
}

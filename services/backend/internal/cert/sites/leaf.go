package sites

import (
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"time"

	"bindnet/backend/internal/cert/authority"
)

// phoneLeafValidity e curta: o app pede outro sempre que liga o tunel.
const phoneLeafValidity = 60 * 24 * time.Hour

// SignLeaf assina com a CA local um certificado de servidor para name, com a
// chave publica (SPKI em DER) de quem pede. A chave privada nunca passa por
// aqui e nada fica guardado: serve o app do celular, que termina o TLS dos
// servicos dentro do proprio aparelho.
func (c *SiteCertificates) SignLeaf(publicKey []byte, name string) (string, error) {
	key, err := x509.ParsePKIXPublicKey(publicKey)
	if err != nil {
		return "", err
	}
	serial, err := authority.RandomSerial()
	if err != nil {
		return "", err
	}
	common := name
	if len(common) > 64 { // limite do CN; o nome que conta e o do SAN
		common = common[:64]
	}
	now := time.Now()
	der, err := x509.CreateCertificate(rand.Reader, &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: common},
		DNSNames:     []string{name},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(phoneLeafValidity),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}, c.ca.Cert, key, c.ca.Key)
	if err != nil {
		return "", err
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})), nil
}

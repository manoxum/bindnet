// ca.go gerencia a autoridade certificadora local usada por
// issuance/issue.go para assinar certificados sob demanda (nunca
// automaticamente por SNI, ao contrario do antigo
// services/worker/cert-proxy). Os parametros criptograficos e a
// importacao da CA legada seguem o mesmo comportamento do cert-proxy
// original - so o armazenamento (Postgres em vez de arquivo) mudou.
package authority

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/pem"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"bindnet/backend/internal/settings"
)

// legacyCertProxyPath e o volume cert_proxy_data, montado somente
// leitura - usado uma unica vez por LoadOrImportCA para trazer a CA
// existente do antigo cert-proxy para o Postgres. Nunca escrito pelo
// backend.
const legacyCertProxyPath = "/certproxy-data"

type LocalCA struct {
	ID             string
	Cert           *x509.Certificate
	Key            *rsa.PrivateKey
	CertificatePEM string
}

// LoadOrImportCA segue o mesmo padrao "load-or-create" de
// loadOrCreateAdmin (auth.go), com um passo intermediario de import:
//  1. Ja existe CA persistida no Postgres -> usa essa, nunca regenera.
//  2. Senao, existe CA legada no volume ro de cert-proxy -> importa para
//     o Postgres (preserva a confianca ja estabelecida nos dispositivos
//     que ja importaram essa CA).
//  3. Senao -> gera uma CA nova com os mesmos parametros do cert-proxy
//     original (RSA 4096, validade de 10 anos).
func LoadOrImportCA(db *sql.DB) (*LocalCA, error) {
	ca, err := readCAFromPostgres(db)
	if err != nil {
		return nil, err
	}
	if ca != nil {
		log.Println("[backend] CA local existente carregada do Postgres")
		return ca, nil
	}

	certPath := filepath.Join(legacyCertProxyPath, "ca.crt")
	keyPath := filepath.Join(legacyCertProxyPath, "ca.key")
	if fileExists(certPath) && fileExists(keyPath) {
		certPEM, err := os.ReadFile(certPath)
		if err != nil {
			return nil, err
		}
		keyPEM, err := os.ReadFile(keyPath)
		if err != nil {
			return nil, err
		}
		cert, key, err := parseCAPEM(certPEM, keyPEM)
		if err != nil {
			return nil, fmt.Errorf("CA legada em %s invalida: %w", legacyCertProxyPath, err)
		}
		ca, err := insertCA(db, cert, string(certPEM), string(keyPEM), "imported")
		if err != nil {
			return nil, err
		}
		ca.Key = key
		log.Println("[backend] CA local legada (cert_proxy_data) importada para o Postgres - dispositivos ja confiando na CA continuam funcionando")
		return ca, nil
	}

	key, err := rsa.GenerateKey(rand.Reader, 4096)
	if err != nil {
		return nil, err
	}
	serialNumber, err := RandomSerial()
	if err != nil {
		return nil, err
	}
	now := time.Now()
	tpl := &x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			CommonName:   settings.CACommonName(context.Background(), db),
			Organization: []string{"Bindnet Docker Stack"},
		},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.AddDate(10, 0, 0),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLenZero:        true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		return nil, err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})

	ca, err = insertCA(db, tpl, string(certPEM), string(keyPEM), "generated")
	if err != nil {
		return nil, err
	}
	ca.Key = key
	log.Println("[backend] nova CA local gerada e persistida no Postgres")
	return ca, nil
}

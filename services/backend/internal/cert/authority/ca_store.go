package authority

import (
	"crypto/rsa"
	"crypto/x509"
	"database/sql"
	"encoding/pem"
	"errors"
	"os"
)

func readCAFromPostgres(db *sql.DB) (*LocalCA, error) {
	var id, certificatePEM, privateKeyPEM string
	err := db.QueryRow(`SELECT id, certificate_pem, private_key_pem FROM ca LIMIT 1`).Scan(&id, &certificatePEM, &privateKeyPEM)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	cert, key, err := parseCAPEM([]byte(certificatePEM), []byte(privateKeyPEM))
	if err != nil {
		return nil, err
	}
	return &LocalCA{ID: id, Cert: cert, Key: key, CertificatePEM: certificatePEM}, nil
}

func insertCA(db *sql.DB, cert *x509.Certificate, certificatePEM, privateKeyPEM, source string) (*LocalCA, error) {
	organization := "Bindnet Docker Stack"
	if len(cert.Subject.Organization) > 0 {
		organization = cert.Subject.Organization[0]
	}
	var id string
	err := db.QueryRow(
		`INSERT INTO ca (common_name, organization, serial_number, certificate_pem, private_key_pem, issued_at, expires_at, source)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id`,
		cert.Subject.CommonName, organization, cert.SerialNumber.String(),
		certificatePEM, privateKeyPEM, cert.NotBefore, cert.NotAfter, source,
	).Scan(&id)
	if err != nil {
		return nil, err
	}
	return &LocalCA{ID: id, Cert: cert, CertificatePEM: certificatePEM}, nil
}

// parseCAPEM segue a mesma decodificacao PEM/PKCS1 usada no antigo
// services/worker/cert-proxy/main.go:parseCA.
func parseCAPEM(certPEM, keyPEM []byte) (*x509.Certificate, *rsa.PrivateKey, error) {
	certBlock, _ := pem.Decode(certPEM)
	if certBlock == nil {
		return nil, nil, errors.New("certificado CA PEM invalido")
	}
	keyBlock, _ := pem.Decode(keyPEM)
	if keyBlock == nil {
		return nil, nil, errors.New("chave CA PEM invalida")
	}
	cert, err := x509.ParseCertificate(certBlock.Bytes)
	if err != nil {
		return nil, nil, err
	}
	key, err := x509.ParsePKCS1PrivateKey(keyBlock.Bytes)
	if err != nil {
		return nil, nil, err
	}
	return cert, key, nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

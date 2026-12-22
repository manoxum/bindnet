package cert

import (
	"crypto/x509"
	"database/sql"
	"encoding/pem"
	"fmt"
	"time"
)

// EnsureLocalServiceCertificate reaproveita material existente; nunca troca a CA
// nem reemite um certificado incompatível sem intervenção do operador.
func EnsureLocalServiceCertificate(db *sql.DB, ca *localCA, name string, domains []string) error {
	var id, certificatePEM, privateKeyPEM string
	var expiry time.Time
	var revoked sql.NullTime
	err := db.QueryRow(`SELECT id, certificate_pem, private_key_pem, expires_at, revoked_at FROM certificates
 WHERE name=$1 ORDER BY created_at DESC LIMIT 1`, name).Scan(&id, &certificatePEM, &privateKeyPEM, &expiry, &revoked)
	if err == sql.ErrNoRows {
		// Sem ":=" aqui: um err novo neste bloco deixava o de fora com
		// sql.ErrNoRows e a primeira emissao falhava sempre, mesmo com o
		// certificado ja gravado.
		var issued *certificateResponse
		issued, err = issueCertificateWithSync(db, ca, name, domains, 2, "years", false)
		if err != nil {
			return err
		}
		id = issued.ID
		err = db.QueryRow(`SELECT certificate_pem, private_key_pem, expires_at FROM certificates WHERE id=$1`, id).Scan(&certificatePEM, &privateKeyPEM, &expiry)
	}
	if err != nil {
		return err
	}
	if revoked.Valid {
		return fmt.Errorf("certificado %s revogado; reveja no painel", name)
	}
	if !expiry.After(time.Now()) {
		return fmt.Errorf("certificado %s expirou; renove no painel", name)
	}
	block, _ := pem.Decode([]byte(certificatePEM))
	if block == nil {
		return fmt.Errorf("certificado %s inválido", name)
	}
	leaf, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return err
	}
	for _, domain := range domains {
		if err := leaf.VerifyHostname(domain); err != nil {
			return fmt.Errorf("certificado %s não cobre %s", name, domain)
		}
	}
	return syncCertificateToNginxUI(db, name, domains, certificatePEM, privateKeyPEM)
}

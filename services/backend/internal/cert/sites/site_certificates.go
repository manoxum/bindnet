package sites

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"time"

	"bindnet/backend/internal/cert/authority"
	"bindnet/backend/internal/cert/issuance"
	"bindnet/backend/internal/cert/nginxfiles"
)

// SiteCertificates emite, renova e remove os certificados dos sites que o
// Bindnet gere para aplicacoes integradas (integrationsites). O
// certificado tem o nome do site e fica em /etc/nginx/ssl/<nome>/.
type SiteCertificates struct {
	db *sql.DB
	ca *authority.LocalCA
}

func NewSiteCertificates(db *sql.DB, ca *authority.LocalCA) *SiteCertificates {
	return &SiteCertificates{db: db, ca: ca}
}

// RenewBefore: com menos do que isto de validade, Ensure emite de novo.
const RenewBefore = 30 * 24 * time.Hour

// Ensure devolve os caminhos (vistos pelo nginx) de um certificado valido
// com este nome que cubra exatamente os dominios. Emite um novo (1 ano)
// quando nao existe, os dominios mudaram ou falta menos de RenewBefore, e
// revoga as versoes anteriores do mesmo nome.
func (c *SiteCertificates) Ensure(ctx context.Context, name string, domains []string) (certPath, keyPath string, renewed bool, err error) {
	certPath, keyPath = nginxfiles.CertificatePaths(name)
	var id string
	err = c.db.QueryRowContext(ctx, `SELECT id::text FROM certificates
		WHERE name = $1 AND revoked_at IS NULL AND expires_at > $2
		AND dns_names @> $3::text[] AND dns_names <@ $3::text[] ORDER BY created_at DESC LIMIT 1`,
		name, time.Now().Add(RenewBefore), domains).Scan(&id)
	if err == nil {
		// Ficheiros apagados a mao: volta a escreve-los a partir do banco.
		if _, statErr := os.Stat(nginxfiles.BackendPath(certPath)); statErr != nil {
			var certPEM, keyPEM string
			if err = c.db.QueryRowContext(ctx, `SELECT certificate_pem, private_key_pem FROM certificates WHERE id::text = $1`, id).Scan(&certPEM, &keyPEM); err != nil {
				return "", "", false, err
			}
			if err = nginxfiles.SyncCertificate(c.db, name, domains, certPEM, keyPEM); err != nil {
				return "", "", false, err
			}
		}
		return certPath, keyPath, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", "", false, err
	}
	issued, err := issuance.IssueCertificateWithSync(c.db, c.ca, name, domains, 1, "years", false)
	if err != nil {
		return "", "", false, err
	}
	var certPEM, keyPEM string
	if err = c.db.QueryRowContext(ctx, `SELECT certificate_pem, private_key_pem FROM certificates WHERE id::text = $1`, issued.ID).Scan(&certPEM, &keyPEM); err != nil {
		return "", "", false, err
	}
	if err = nginxfiles.SyncCertificate(c.db, name, domains, certPEM, keyPEM); err != nil {
		return "", "", false, err
	}
	_, _ = c.db.ExecContext(ctx, `UPDATE certificates SET revoked_at = CURRENT_TIMESTAMP WHERE name = $1 AND id::text <> $2 AND revoked_at IS NULL`, name, issued.ID)
	return certPath, keyPath, true, nil
}

// Remove revoga os certificados com este nome e apaga a pasta no nginx.
func (c *SiteCertificates) Remove(ctx context.Context, name string) error {
	if _, err := c.db.ExecContext(ctx, `UPDATE certificates SET revoked_at = CURRENT_TIMESTAMP WHERE name = $1 AND revoked_at IS NULL`, name); err != nil {
		return err
	}
	certPath, _ := nginxfiles.CertificatePaths(name)
	return os.RemoveAll(filepath.Dir(nginxfiles.BackendPath(certPath)))
}

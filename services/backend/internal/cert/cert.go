// Package cert e a fachada da gestao de certificados do Bindnet: a CA local
// (authority), a emissao e revogacao (issuance), os ficheiros no nginx
// (nginxfiles), a CA de outros nos (peerca), as aplicacoes integradas
// (integrations) e os certificados dos sites geridos (sites).
package cert

import (
	"context"
	"database/sql"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/cert/authority"
	"bindnet/backend/internal/cert/integrations"
	"bindnet/backend/internal/cert/issuance"
	"bindnet/backend/internal/cert/peerca"
	"bindnet/backend/internal/cert/sites"
	"bindnet/backend/internal/workerapi"
)

// SiteCertificates emite, renova e remove os certificados dos sites geridos.
type SiteCertificates = sites.SiteCertificates

// RenewBefore: com menos do que isto de validade, Ensure emite de novo.
const RenewBefore = sites.RenewBefore

// NewSiteCertificates liga os certificados dos sites ao banco e a CA local.
func NewSiteCertificates(db *sql.DB, ca *authority.LocalCA) *SiteCertificates {
	return sites.NewSiteCertificates(db, ca)
}

// LoadOrImportCA carrega a CA local, importa a legada ou gera uma nova.
func LoadOrImportCA(db *sql.DB) (*authority.LocalCA, error) { return authority.LoadOrImportCA(db) }

// SyncIssuedCertificatesToNginx regrava no nginx os certificados ativos (boot).
func SyncIssuedCertificatesToNginx(db *sql.DB) error {
	return issuance.SyncIssuedCertificatesToNginx(db)
}

// EnsureLocalServiceCertificate garante o certificado de um servico local.
func EnsureLocalServiceCertificate(db *sql.DB, ca *authority.LocalCA, name string, domains []string) error {
	return sites.EnsureLocalServiceCertificate(db, ca, name, domains)
}

// RegisterCertificateRoutes regista as rotas dos certificados, da CA local e
// da CA de outros nos.
func RegisterCertificateRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, ca *authority.LocalCA, worker *workerapi.Client, audit *audit.Client) {
	issuance.RegisterRoutes(mux, admin, db, ca, audit)
	authority.RegisterRoutes(mux, admin, ca, worker, audit)
	peerca.RegisterRoute(mux, db)
}

// RegisterIntegrationRoutes fornece uma chave limitada a emissao de certificados.
func RegisterIntegrationRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, ca *authority.LocalCA, aud *audit.Client) {
	integrations.RegisterIntegrationRoutes(mux, admin, db, ca, aud)
}

// RequireIntegrationToken valida o Bearer de integracao e devolve o id do
// token (escreve 401 e devolve false quando invalido).
func RequireIntegrationToken(w http.ResponseWriter, r *http.Request, db *sql.DB) (string, bool) {
	return integrations.RequireIntegrationToken(w, r, db)
}

// IssuePermanentIntegrationToken emite um token de integracao sem
// expiracao (revogavel) para uma aplicacao integrada automaticamente.
func IssuePermanentIntegrationToken(ctx context.Context, db *sql.DB, name string) (id, token string, err error) {
	return integrations.IssuePermanentIntegrationToken(ctx, db, name)
}

// RevokeIntegrationToken revoga um token pelo id (sem efeito se ja revogado).
func RevokeIntegrationToken(ctx context.Context, db *sql.DB, id string) error {
	return integrations.RevokeIntegrationToken(ctx, db, id)
}

// Package integrationsites e a API pela qual aplicacoes integradas (o
// KaxaFirme) publicam sites no nginx de borda: o Bindnet valida, gera a
// configuracao, emite e renova o certificado da CA local, regista o site
// (integration_sites) e remove tudo quando a aplicacao pede. A aplicacao
// nunca escreve no /etc/nginx nem envia configuracao nginx crua.
package integrationsites

import (
	"database/sql"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/integrationsites/publishing"
)

// Service publica os sites das integracoes (ver publishing).
type Service = publishing.Service

// NewService cria o servico; root e a raiz do volume nginx_config no backend.
func NewService(db *sql.DB, edge publishing.Edge, certs publishing.Certificates, root string) *Service {
	return publishing.NewService(db, edge, certs, root)
}

// TokenCheck valida o Bearer de integracao (cert.RequireIntegrationToken).
type TokenCheck func(http.ResponseWriter, *http.Request, *sql.DB) (string, bool)

// RegisterRoutes: API v2 de integracao (sites geridos pelo Bindnet e
// verificacao DNS). /certificates (v1) continua em cert/ para as versoes
// antigas do KaxaFirme.
func RegisterRoutes(mux *http.ServeMux, svc *publishing.Service, token TokenCheck, aud *audit.Client) {
	registerSites(mux, svc, token, aud)
	registerChecks(mux, svc, token)
}

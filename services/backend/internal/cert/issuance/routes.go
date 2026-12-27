// routes.go expoe via HTTP a gestao de certificados
// (certificates.go; as da CA estao em authority). Substitui o antigo registrarRotasCertProxy
// (so leitura). Quase todas as rotas exigem sessao - excecao
// deliberada: GET /api/mesh/ca, que devolve so o certificado publico
// da CA (nunca a chave privada) sem autenticacao, para que outros nos
// da malha Bindnet consigam buscar essa CA e o usuario decidir se
// confia nela, igual ao antigo cert-proxy (que servia /ca.crt
// anonimamente na porta 80) - so que agora escopado a essa unica rota.
package issuance

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/cert/authority"
)

// RegisterRoutes regista as rotas dos certificados emitidos pela CA local.
func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, ca *authority.LocalCA, audit *audit.Client) {
	registerListRoutes(mux, admin, db)
	registerIssueRoutes(mux, admin, db, ca, audit)
	registerRevokeRoutes(mux, admin, db, audit)
}

// registerListRoutes: listagens e descarga do certificado publico.
func registerListRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB) {
	mux.HandleFunc("GET /api/certificates", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		certificates, err := listCertificates(db, false)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(certificates)
	}))

	mux.HandleFunc("GET /api/certificates/revoked", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		certificates, err := listCertificates(db, true)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(certificates)
	}))

	mux.HandleFunc("GET /api/certificates/{id}/download", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		name, certificatePEM, err := certificatePEMByID(db, r.PathValue("id"))
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "certificado nao encontrado", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		authority.ServeCertificate(w, certificatePEM, name+".crt")
	}))
}

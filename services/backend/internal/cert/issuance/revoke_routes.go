package issuance

import (
	"database/sql"
	"errors"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/cert/nginxfiles"
)

// registerRevokeRoutes: revogacao e eliminacao permanente.
func registerRevokeRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, audit *audit.Client) {
	mux.HandleFunc("DELETE /api/certificates/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		username, _ := auth.SessionUser(r, admin)
		name, err := revokeCertificate(db, id)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "certificado nao encontrado", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := nginxfiles.RemoveCertificate(name); err != nil {
			http.Error(w, "certificado revogado no Bindnet, mas falhou ao remover do nginx: "+err.Error(), http.StatusInternalServerError)
			return
		}
		audit.Record(r.Context(), "certificate_revoked", username, map[string]any{"id": id, "name": name})
		w.WriteHeader(http.StatusNoContent)
	}))

	mux.HandleFunc("DELETE /api/certificates/{id}/permanent", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		username, _ := auth.SessionUser(r, admin)
		name, err := revokedCertificateNameByID(db, id)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "certificado nao encontrado", http.StatusNotFound)
			return
		}
		if errors.Is(err, errCertificateNotRevoked) {
			http.Error(w, "apenas certificados revogados podem ser eliminados permanentemente", http.StatusConflict)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		nameInUse, err := ActiveCertificateUsesName(db, name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !nameInUse {
			if err := nginxfiles.RemoveCertificate(name); err != nil {
				http.Error(w, "falhou ao limpar certificado no nginx: "+err.Error(), http.StatusInternalServerError)
				return
			}
		}
		if err := permanentlyDeleteCertificate(db, id); errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "certificado revogado nao encontrado", http.StatusNotFound)
			return
		} else if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		audit.Record(r.Context(), "certificate_permanently_deleted", username, map[string]any{"id": id, "name": name})
		w.WriteHeader(http.StatusNoContent)
	}))
}

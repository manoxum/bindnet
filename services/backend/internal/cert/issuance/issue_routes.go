package issuance

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/cert/authority"
	"bindnet/backend/internal/cert/issuance/subject"
)

// issueCertificateRequest.Domains vira um unico certificado com todos
// os dominios/IPs como SAN - ver comentario de issueCertificate em
// issue.go. Aceita dominio curinga (ex.: "*.mydomain") em
// qualquer posicao da lista. ValidityQuantity/ValidityUnit sao
// opcionais - vazios/invalidos caem para o padrao de 2 anos.
type issueCertificateRequest struct {
	Name             string   `json:"name"`
	Domains          []string `json:"domains"`
	ValidityQuantity int      `json:"validityQuantity,omitempty"`
	ValidityUnit     string   `json:"validityUnit,omitempty"`
}

type reissueCertificateRequest struct {
	Domains          []string `json:"domains"`
	ValidityQuantity int      `json:"validityQuantity,omitempty"`
	ValidityUnit     string   `json:"validityUnit,omitempty"`
}

// registerIssueRoutes: emissao e reemissao.
func registerIssueRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, ca *authority.LocalCA, audit *audit.Client) {
	mux.HandleFunc("POST /api/certificates", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var req issueCertificateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "corpo da requisicao invalido", http.StatusBadRequest)
			return
		}
		name, err := subject.NormalizeCertificateName(req.Name)
		if err != nil {
			http.Error(w, "campo 'name' obrigatorio e deve ter no maximo 100 caracteres, sem barras", http.StatusBadRequest)
			return
		}
		if !subject.HasNonEmptyDomain(req.Domains) {
			http.Error(w, "campo 'domains' obrigatorio (ao menos um dominio ou IP)", http.StatusBadRequest)
			return
		}
		nameInUse, err := ActiveCertificateUsesName(db, name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if nameInUse {
			http.Error(w, "ja existe um certificado ativo com esse nome", http.StatusConflict)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		cert, err := issueCertificate(db, ca, name, req.Domains, req.ValidityQuantity, req.ValidityUnit)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		audit.Record(r.Context(), "certificate_issued", username, map[string]any{
			"id": cert.ID, "name": cert.Name, "domain": cert.Domain, "domains": append(cert.DNSNames, cert.IPAddresses...),
		})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(cert)
	}))

	mux.HandleFunc("PUT /api/certificates/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var req reissueCertificateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || !subject.HasNonEmptyDomain(req.Domains) {
			http.Error(w, "campo 'domains' obrigatorio (ao menos um dominio ou IP)", http.StatusBadRequest)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		cert, err := reissueCertificate(db, ca, r.PathValue("id"), req.Domains, req.ValidityQuantity, req.ValidityUnit)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "certificado nao encontrado", http.StatusNotFound)
			return
		}
		if errors.Is(err, errCertificateRevoked) {
			http.Error(w, "certificado revogado nao pode ser reemitido", http.StatusConflict)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		audit.Record(r.Context(), "certificate_reissued", username, map[string]any{
			"replacesId": r.PathValue("id"), "id": cert.ID, "name": cert.Name,
			"domain": cert.Domain, "domains": append(cert.DNSNames, cert.IPAddresses...),
		})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(cert)
	}))
}

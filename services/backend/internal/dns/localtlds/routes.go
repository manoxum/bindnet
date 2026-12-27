// Package localtlds guarda os TLDs locais (local_dns_tlds): os sufixos que o
// dns-provider resolve neste computador, com endereco automatico ou fixo.
package localtlds

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
)

func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, audit *audit.Client) {
	mux.HandleFunc("GET /api/dns/local-tlds", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		entries, err := loadLocalTLDs(r.Context(), db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(entries)
	}))

	mux.HandleFunc("PUT /api/dns/local-tlds", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var entries []localTLD
		if err := json.NewDecoder(r.Body).Decode(&entries); err != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		normalized, err := normalizeLocalTLDs(entries)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := replaceLocalTLDs(r.Context(), db, normalized); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "dns_local_tlds_changed", username, map[string]any{"tlds": normalized})
		w.WriteHeader(http.StatusNoContent)
	}))
}

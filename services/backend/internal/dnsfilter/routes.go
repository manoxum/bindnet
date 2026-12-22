package dnsfilter

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
)

func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, aud *audit.Client) {
	mux.HandleFunc("GET /api/dns/global-filter", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		filter, err := loadGlobal(r.Context(), db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, filter)
	}))

	// PUT substitui o filtro inteiro. O dns-provider aplica no proximo poll
	// (assinatura de conteudo inclui updated_at), sem reiniciar nada.
	mux.HandleFunc("PUT /api/dns/global-filter", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var req GlobalFilter
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "pedido invalido", http.StatusBadRequest)
			return
		}
		filter, err := normalizeGlobal(r.Context(), db, req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := saveGlobal(r.Context(), db, filter); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "dns_global_filter_changed", username, map[string]any{
			"enabled": filter.Enabled, "categories": filter.BlockCategories,
		})
		writeJSON(w, filter)
	}))
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

package library

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/files/reply"
	"bindnet/backend/internal/files/storage"
)

// RegisterPublicToggleRoutes deixa o painel ligar/desligar a disponibilizacao
// de um ficheiro ou de uma caixa pelo link do gateway (Pangolin).
func RegisterPublicToggleRoutes(mux *http.ServeMux, admin *auth.Administrator, svc *storage.Service, aud *audit.Client) {
	toggle := func(table, action string) http.HandlerFunc {
		return auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Enabled bool `json:"enabled"`
			}
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 512)).Decode(&req) != nil {
				http.Error(w, "corpo inválido", http.StatusBadRequest)
				return
			}
			if req.Enabled && svc.GatewayURL(r.Context()) == "" {
				http.Error(w, "configure primeiro o gateway da malha (link Pangolin) em Bindnets", http.StatusConflict)
				return
			}
			res, err := svc.DB.ExecContext(r.Context(), `UPDATE `+table+` SET public_link = $2 WHERE id::text = $1`, r.PathValue("id"), req.Enabled)
			if err == nil {
				if n, _ := res.RowsAffected(); n == 0 {
					err = sql.ErrNoRows
				}
			}
			if err == nil {
				username, _ := auth.SessionUser(r, admin)
				aud.Record(r.Context(), action, username, map[string]any{"id": r.PathValue("id"), "enabled": req.Enabled})
			}
			reply.JSONStatus(w, map[string]bool{"enabled": req.Enabled}, err, http.StatusNotFound)
		})
	}
	mux.HandleFunc("POST /api/files/item/{id}/public", toggle("shared_files", "file_public_link_set"))
	mux.HandleFunc("POST /api/files/boxes/{id}/public", toggle("file_drop_boxes", "file_box_public_link_set"))
}

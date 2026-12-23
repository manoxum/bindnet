package files

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
)

// gatewayURL e o link publico (Pangolin) do gateway da malha deste no; ""
// quando ainda nao ha gateway configurado.
func (s *Service) gatewayURL(ctx context.Context) string {
	var raw string
	if err := s.db.QueryRowContext(ctx, `SELECT public_url FROM mesh_gateway WHERE id = 1`).Scan(&raw); err != nil {
		return ""
	}
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return ""
	}
	return "https://" + u.Host
}

// publicURL monta o link pelo gateway (/_bindnet/files/<caminho>) de um item
// marcado como publico; "" se nao for publico ou nao houver gateway.
func (s *Service) publicURL(ctx context.Context, path string, enabled bool) string {
	if !enabled || strings.HasSuffix(path, "/") {
		return ""
	}
	base := s.gatewayURL(ctx)
	if base == "" {
		return ""
	}
	return base + "/_bindnet/files/" + path
}

// RegisterPublicToggleRoutes deixa o painel ligar/desligar a disponibilizacao
// de um ficheiro ou de uma caixa pelo link do gateway (Pangolin).
func RegisterPublicToggleRoutes(mux *http.ServeMux, admin *auth.Administrator, svc *Service, aud *audit.Client) {
	toggle := func(table, action string) http.HandlerFunc {
		return auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Enabled bool `json:"enabled"`
			}
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 512)).Decode(&req) != nil {
				http.Error(w, "corpo inválido", http.StatusBadRequest)
				return
			}
			if req.Enabled && svc.gatewayURL(r.Context()) == "" {
				http.Error(w, "configure primeiro o gateway da malha (link Pangolin) em Bindnets", http.StatusConflict)
				return
			}
			res, err := svc.db.ExecContext(r.Context(), `UPDATE `+table+` SET public_link = $2 WHERE id::text = $1`, r.PathValue("id"), req.Enabled)
			if err == nil {
				if n, _ := res.RowsAffected(); n == 0 {
					err = sql.ErrNoRows
				}
			}
			if err == nil {
				username, _ := auth.SessionUser(r, admin)
				aud.Record(r.Context(), action, username, map[string]any{"id": r.PathValue("id"), "enabled": req.Enabled})
			}
			respondStatus(w, map[string]bool{"enabled": req.Enabled}, err, http.StatusNotFound)
		})
	}
	mux.HandleFunc("POST /api/files/item/{id}/public", toggle("shared_files", "file_public_link_set"))
	mux.HandleFunc("POST /api/files/boxes/{id}/public", toggle("file_drop_boxes", "file_box_public_link_set"))
}

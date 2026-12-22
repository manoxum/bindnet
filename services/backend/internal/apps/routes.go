package apps

import (
	"encoding/json"
	"errors"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
)

func writeError(w http.ResponseWriter, err error) {
	var conflict *ConflictError
	if errors.As(err, &conflict) {
		// O painel usa a lista de sites para pedir confirmacao da substituicao.
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(map[string]any{"error": err.Error(), "domain": conflict.Domain, "sites": conflict.Sites})
		return
	}
	status := http.StatusBadGateway
	switch {
	case errors.Is(err, ErrInvalid):
		status = http.StatusBadRequest
	case errors.Is(err, ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, ErrConflict):
		status = http.StatusConflict
	}
	http.Error(w, err.Error(), status)
}

// RegisterRoutes expoe o separador Integracoes -> Aplicacoes.
func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, s *Service, aud *audit.Client) {
	mux.HandleFunc("GET /api/integrations/apps", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		views, err := s.List(r.Context())
		if err != nil {
			writeError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(views)
	}))
	mux.HandleFunc("POST /api/integrations/apps/{id}/integrate", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var body struct {
			Replace bool `json:"replace"`
		}
		if r.ContentLength != 0 {
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
				http.Error(w, "pedido inválido", http.StatusBadRequest)
				return
			}
		}
		view, err := s.Integrate(r.Context(), id, body.Replace)
		if err != nil {
			writeError(w, err)
			return
		}
		user, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "app_integrated", user, map[string]any{"app": id, "domain": view.Domain, "status": view.Status, "replacedSites": view.ReplacedSites})
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(view)
	}))
	mux.HandleFunc("DELETE /api/integrations/apps/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if err := s.Remove(r.Context(), id); err != nil {
			writeError(w, err)
			return
		}
		user, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "app_integration_removed", user, map[string]any{"app": id})
		w.WriteHeader(http.StatusNoContent)
	}))
}

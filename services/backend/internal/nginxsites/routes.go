package nginxsites

import (
	"encoding/json"
	"errors"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
)

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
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

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

// RegisterRoutes expoe a gestao basica do nginx (pagina Nginx do painel,
// aberta em https://nginx.local.com).
func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, m *Manager, aud *audit.Client) {
	mux.HandleFunc("GET /api/nginx/sites", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		sites, err := m.List()
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, sites)
	}))
	mux.HandleFunc("GET /api/nginx/sites/{name}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		content, err := m.Read(r.PathValue("name"))
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, map[string]string{"name": r.PathValue("name"), "content": content})
	}))
	mux.HandleFunc("PUT /api/nginx/sites/{name}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Content string `json:"content"`
			Enable  bool   `json:"enable"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, MaxSiteSize+4096)).Decode(&req); err != nil {
			writeError(w, ErrInvalid)
			return
		}
		name := r.PathValue("name")
		if err := m.Save(r.Context(), name, req.Content, req.Enable); err != nil {
			writeError(w, err)
			return
		}
		user, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "nginx_site_saved", user, map[string]any{"name": name})
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, action := range []struct {
		path    string
		enabled bool
	}{{"enable", true}, {"disable", false}} {
		action := action
		mux.HandleFunc("POST /api/nginx/sites/{name}/"+action.path, auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
			name := r.PathValue("name")
			if err := m.SetEnabled(r.Context(), name, action.enabled); err != nil {
				writeError(w, err)
				return
			}
			user, _ := auth.SessionUser(r, admin)
			aud.Record(r.Context(), "nginx_site_"+action.path+"d", user, map[string]any{"name": name})
			w.WriteHeader(http.StatusNoContent)
		}))
	}
	mux.HandleFunc("DELETE /api/nginx/sites/{name}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		if err := m.Delete(r.Context(), name); err != nil {
			writeError(w, err)
			return
		}
		user, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "nginx_site_deleted", user, map[string]any{"name": name})
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.HandleFunc("GET /api/nginx/check", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		result, err := m.Check(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		writeJSON(w, result)
	}))
	mux.HandleFunc("POST /api/nginx/reload", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		if err := m.Reload(r.Context()); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		user, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "nginx_reloaded", user, nil)
		w.WriteHeader(http.StatusNoContent)
	}))
}

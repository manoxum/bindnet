package exposure

import (
	"encoding/json"
	"errors"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/dns"
	"bindnet/backend/internal/exposure/naming"
	"bindnet/backend/internal/exposure/registry"
)

type overview struct {
	AutoExpose bool                `json:"autoExpose"`
	Zones      []string            `json:"zones"`
	LocalTLDs  []string            `json:"localTlds"`
	Exposures  []registry.Exposure `json:"exposures"`
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusBadGateway
	switch {
	case errors.Is(err, ErrInvalid):
		status = http.StatusBadRequest
	case errors.Is(err, ErrConflict):
		status = http.StatusConflict
	}
	http.Error(w, err.Error(), status)
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

// RegisterRoutes expoe a gestao das exposicoes na malha.
func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, s *Service, aud *audit.Client) {
	mux.HandleFunc("GET /api/mesh/exposures", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		config, zones, err := s.config(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		items, err := registry.List(r.Context(), s.db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, overview{AutoExpose: registry.AutoExposeEnabled(config), Zones: zones, LocalTLDs: naming.LocalTLDs(config[dns.KeyLocalTLDs]), Exposures: items})
	}))

	mux.HandleFunc("POST /api/mesh/exposures", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Service string `json:"service"`
			Name    string `json:"name"`
			Zone    string `json:"zone"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
			http.Error(w, "pedido inválido", http.StatusBadRequest)
			return
		}
		item, err := s.Create(r.Context(), req.Service, req.Name, req.Zone)
		if err != nil {
			writeError(w, err)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "mesh_exposure_created", username, map[string]any{"fqdn": item.FQDN, "service": item.Service})
		writeJSON(w, item)
	}))

	mux.HandleFunc("DELETE /api/mesh/exposures/{fqdn}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		fqdn := r.PathValue("fqdn")
		if !naming.ValidName(fqdn) {
			http.Error(w, "nome inválido", http.StatusBadRequest)
			return
		}
		if err := s.Remove(r.Context(), fqdn); err != nil {
			writeError(w, err)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "mesh_exposure_removed", username, map[string]any{"fqdn": fqdn})
		w.WriteHeader(http.StatusNoContent)
	}))

	mux.HandleFunc("PUT /api/mesh/exposures/auto", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Enabled bool `json:"enabled"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
			http.Error(w, "pedido inválido", http.StatusBadRequest)
			return
		}
		if err := registry.SetAutoExpose(r.Context(), s.db, req.Enabled); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		result, err := s.Reconcile(r.Context())
		username, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "mesh_auto_expose_changed", username, map[string]any{"enabled": req.Enabled, "added": result.Added, "removed": result.Removed})
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, result)
	}))
}

package httplog

import (
	"encoding/json"
	"net/http"
	"strconv"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
)

func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, svc *Service, aud *audit.Client) {
	mux.HandleFunc("GET /api/http-log", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		cursor, _ := strconv.ParseInt(q.Get("cursor"), 10, 64)
		limit, err := strconv.Atoi(q.Get("limit"))
		if err != nil || limit < 1 || limit > 1000 {
			limit = 300
		}
		requests, next, err := svc.Read(cursor, Filter{Host: q.Get("host"), Query: q.Get("q"), Status: q.Get("status")}, limit)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]any{"enabled": svc.Enabled(), "cursor": next, "requests": requests})
	}))
	mux.HandleFunc("PUT /api/http-log/config", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Enabled bool `json:"enabled"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 512)).Decode(&req); err != nil {
			http.Error(w, "pedido invalido", http.StatusBadRequest)
			return
		}
		if err := svc.SetEnabled(r.Context(), req.Enabled); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "http_log_toggled", username, map[string]any{"enabled": req.Enabled})
		writeJSON(w, map[string]bool{"enabled": req.Enabled})
	}))
	mux.HandleFunc("DELETE /api/http-log", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		if err := svc.Clear(); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(value)
}

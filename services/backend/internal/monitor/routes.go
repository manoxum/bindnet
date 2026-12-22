package monitor

import (
	"database/sql"
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"strings"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
)

type targetRequest struct {
	Name            string `json:"name"`
	Kind            string `json:"kind"`
	Target          string `json:"target"`
	IntervalSeconds int    `json:"intervalSeconds"`
	Enabled         bool   `json:"enabled"`
}

func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, aud *audit.Client) {
	mux.HandleFunc("GET /api/monitor/targets", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		targets, err := listTargets(r.Context(), db)
		respond(w, targets, err)
	}))
	mux.HandleFunc("GET /api/monitor/events", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		events, err := recentEvents(r.Context(), db, 50)
		respond(w, events, err)
	}))
	mux.HandleFunc("POST /api/monitor/targets", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		req, ok := decodeTarget(w, r)
		if !ok {
			return
		}
		var id string
		err := db.QueryRowContext(r.Context(), `
			INSERT INTO monitor_targets (name, kind, target, interval_seconds, enabled) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
			req.Name, req.Kind, req.Target, req.IntervalSeconds, req.Enabled).Scan(&id)
		username, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "monitor_target_created", username, map[string]any{"name": req.Name, "target": req.Target})
		respond(w, map[string]string{"id": id}, err)
	}))
	mux.HandleFunc("PUT /api/monitor/targets/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		req, ok := decodeTarget(w, r)
		if !ok {
			return
		}
		_, err := db.ExecContext(r.Context(), `
			UPDATE monitor_targets SET name = $2, kind = $3, target = $4, interval_seconds = $5, enabled = $6,
				status = 'unknown', checked_at = NULL WHERE id::text = $1`,
			r.PathValue("id"), req.Name, req.Kind, req.Target, req.IntervalSeconds, req.Enabled)
		respond(w, map[string]string{"id": r.PathValue("id")}, err)
	}))
	mux.HandleFunc("DELETE /api/monitor/targets/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		_, err := db.ExecContext(r.Context(), `DELETE FROM monitor_events WHERE target_id::text = $1`, id)
		if err == nil {
			_, err = db.ExecContext(r.Context(), `DELETE FROM monitor_targets WHERE id::text = $1`, id)
		}
		respond(w, map[string]string{"id": id}, err)
	}))
}

func decodeTarget(w http.ResponseWriter, r *http.Request) (targetRequest, bool) {
	var req targetRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
		http.Error(w, "pedido invalido", http.StatusBadRequest)
		return req, false
	}
	if msg := validateTarget(&req); msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return req, false
	}
	return req, true
}

func validateTarget(req *targetRequest) string {
	req.Name, req.Target = strings.TrimSpace(req.Name), strings.TrimSpace(req.Target)
	if req.Name == "" || len(req.Name) > 80 || len(req.Target) > 500 {
		return "nome (max. 80) e alvo (max. 500) obrigatorios"
	}
	if req.IntervalSeconds < 30 || req.IntervalSeconds > 3600 {
		return "intervalo entre 30 e 3600 segundos"
	}
	switch req.Kind {
	case "http":
		parsed, err := url.Parse(req.Target)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return "URL invalido (http:// ou https://)"
		}
	case "tcp":
		if host, port, err := net.SplitHostPort(req.Target); err != nil || host == "" || port == "" {
			return "alvo TCP deve ser host:porta"
		}
	default:
		return "tipo deve ser 'http' ou 'tcp'"
	}
	return ""
}

func respond(w http.ResponseWriter, value any, err error) {
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

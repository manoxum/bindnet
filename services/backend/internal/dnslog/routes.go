package dnslog

import (
	"database/sql"
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
)

var allowedKinds = map[string]bool{"": true, "local": true, "mesh": true, "public": true, "blocked": true, "nxdomain": true}

func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, aud *audit.Client) {
	mux.HandleFunc("GET /api/dns/query-log", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		filter, ok := parseFilter(w, r)
		if !ok {
			return
		}
		entries, err := listEntries(r.Context(), db, filter)
		respond(w, entries, err)
	}))
	mux.HandleFunc("GET /api/dns/query-log/stats", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		stats, err := loadStats(r.Context(), db)
		respond(w, stats, err)
	}))
	mux.HandleFunc("GET /api/dns/query-log/config", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		cfg, err := loadConfig(r.Context(), db)
		respond(w, cfg, err)
	}))
	mux.HandleFunc("PUT /api/dns/query-log/config", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var cfg Config
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&cfg); err != nil || cfg.RetentionHours < 1 || cfg.RetentionHours > 168 {
			http.Error(w, "configuracao invalida (retencao entre 1 e 168 horas)", http.StatusBadRequest)
			return
		}
		if err := saveConfig(r.Context(), db, cfg); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "dns_query_log_config_changed", username, map[string]any{"enabled": cfg.Enabled, "retentionHours": cfg.RetentionHours})
		respond(w, cfg, nil)
	}))
	mux.HandleFunc("DELETE /api/dns/query-log", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		if err := clearEntries(r.Context(), db); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "dns_query_log_cleared", username, nil)
		w.WriteHeader(http.StatusNoContent)
	}))
}

func parseFilter(w http.ResponseWriter, r *http.Request) (Filter, bool) {
	q := r.URL.Query()
	f := Filter{Limit: 200, Search: strings.TrimSpace(q.Get("q")), Kind: q.Get("kind")}
	if v := q.Get("after"); v != "" {
		after, err := strconv.ParseInt(v, 10, 64)
		if err != nil || after < 0 {
			http.Error(w, "after invalido", http.StatusBadRequest)
			return f, false
		}
		f.AfterID = after
	}
	if v := q.Get("limit"); v != "" {
		if limit, err := strconv.Atoi(v); err == nil && limit > 0 && limit <= 1000 {
			f.Limit = limit
		}
	}
	if client := q.Get("client"); client != "" {
		if net.ParseIP(client) == nil {
			http.Error(w, "client invalido", http.StatusBadRequest)
			return f, false
		}
		f.ClientIP = client
	}
	if !allowedKinds[f.Kind] || len(f.Search) > 253 {
		http.Error(w, "filtro invalido", http.StatusBadRequest)
		return f, false
	}
	return f, true
}

func respond(w http.ResponseWriter, value any, err error) {
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

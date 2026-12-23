package notify

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
)

var chatIDPattern = regexp.MustCompile(`^-?[0-9]{1,20}$|^@[A-Za-z0-9_]{4,64}$`)

func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, aud *audit.Client) {
	// Centro de notificacoes do painel (sino).
	mux.HandleFunc("GET /api/notifications", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		items, unread, err := List(r.Context(), db, limit)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]any{"items": items, "unread": unread})
	}))
	mux.HandleFunc("POST /api/notifications/read", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			IDs []int64 `json:"ids"`
		}
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req)
		if err := MarkRead(r.Context(), db, req.IDs); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.HandleFunc("DELETE /api/notifications", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		if err := Clear(r.Context(), db); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.HandleFunc("GET /api/notify/config", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		cfg, err := Load(r.Context(), db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, cfg.Public())
	}))
	mux.HandleFunc("PUT /api/notify/config", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var req PublicConfig
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
			http.Error(w, "pedido invalido", http.StatusBadRequest)
			return
		}
		current, err := Load(r.Context(), db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		next, err := merge(current, req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := save(r.Context(), db, next); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "notify_config_changed", username, map[string]any{"ntfy": next.NtfyURL != "", "telegram": next.TelegramToken != ""})
		writeJSON(w, next.Public())
	}))
	mux.HandleFunc("POST /api/notify/test", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		cfg, err := Load(r.Context(), db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if cfg.NtfyURL == "" && cfg.TelegramToken == "" {
			http.Error(w, "nenhum canal configurado", http.StatusBadRequest)
			return
		}
		if err := SendWith(r.Context(), cfg, "Bindnet", "Notificação de teste do painel."); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
}

// merge valida o pedido e aplica-o sobre a configuracao atual (token do
// Telegram vazio mantem o guardado; ClearTelegram apaga-o).
func merge(current Config, req PublicConfig) (Config, error) {
	next := current
	next.NtfyURL = strings.TrimSpace(req.NtfyURL)
	if next.NtfyURL != "" {
		parsed, err := url.Parse(next.NtfyURL)
		if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" || len(next.NtfyURL) > 300 {
			return current, errText("URL do ntfy invalido (ex.: https://ntfy.sh/o-meu-topico)")
		}
	}
	if req.ClearTelegram {
		next.TelegramToken, next.TelegramChatID = "", ""
	} else {
		if token := strings.TrimSpace(req.TelegramToken); token != "" {
			if len(token) > 100 || !strings.Contains(token, ":") {
				return current, errText("token do Telegram invalido")
			}
			next.TelegramToken = token
		}
		next.TelegramChatID = strings.TrimSpace(req.TelegramChatID)
		if next.TelegramChatID != "" && !chatIDPattern.MatchString(next.TelegramChatID) {
			return current, errText("chat ID do Telegram invalido")
		}
	}
	if req.AlertDailyUsageMB < 0 || req.AlertDailyUsageMB > 10_000_000 {
		return current, errText("limite de consumo invalido")
	}
	next.AlertNewDevice = req.AlertNewDevice
	next.AlertDailyUsageMB = req.AlertDailyUsageMB
	return next, nil
}

type errText string

func (e errText) Error() string { return string(e) }

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

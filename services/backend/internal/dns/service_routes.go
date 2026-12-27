package dns

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/dns/dnsconfig"
	"bindnet/backend/internal/dns/edgenames"
	"bindnet/backend/internal/hotspot/store"
	"bindnet/backend/internal/platform/config"
	"bindnet/backend/internal/workerapi"
)

// registerServiceRoutes aplica a configuracao pelo worker e consulta o servico.
func registerServiceRoutes(mux *http.ServeMux, worker *workerapi.Client, admin *auth.Administrator, audit *audit.Client, db *sql.DB) {
	mux.HandleFunc("POST /api/dns/apply", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		hotspotConfig, err := store.GetHotspotConfig(r.Context(), db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		dnsConfig, err := dnsconfig.Load(r.Context(), db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		// O worker tambem usa DNS_LOCAL_TLDS/DOMAINS para manter as rotas
		// route-only do resolved/NetworkManager sincronizadas com o
		// dns-provider. Sem isso, o servidor sabe responder um sufixo novo,
		// mas consultas normais do host continuam indo para o DNS publico.
		for key, value := range dnsConfig {
			hotspotConfig[key] = value
		}
		if err := worker.Call(r.Context(), http.MethodPost, "/dns/apply", hotspotConfig, nil); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "dns_applied", username, nil)
		w.WriteHeader(http.StatusNoContent)
	}))

	mux.HandleFunc("GET /api/dns/logs", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_ = worker.StreamLogs(r.Context(), w, "dns-provider", r.URL.Query().Get("follow") == "true", "")
	}))

	mux.HandleFunc("GET /api/dns/discovered-servers", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(edgenames.Scan(config.Getenv("NGINX_CONFIG_PATH", edgenames.DefaultConfigPath)))
	}))

	mux.HandleFunc("POST /api/dns/test", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Hostname string `json:"hostname"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Hostname == "" {
			http.Error(w, "campo 'hostname' obrigatorio", http.StatusBadRequest)
			return
		}
		hotspotConfig, err := store.GetHotspotConfig(r.Context(), db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		var result json.RawMessage
		body := map[string]string{"hostname": req.Hostname, "server": hotspotConfig["HOTSPOT_GATEWAY"]}
		if err := worker.Call(r.Context(), http.MethodPost, "/network/dns-test", body, &result); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(result)
	}))
}

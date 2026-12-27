package dns

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/dns/dnsconfig"
	"bindnet/backend/internal/dns/peers"
	"bindnet/backend/internal/meshmode"
	"bindnet/backend/internal/workerapi"
)

func RegisterDNSRoutes(mux *http.ServeMux, worker *workerapi.Client, admin *auth.Administrator, audit *audit.Client, db *sql.DB) {
	registerNodeRoutes(mux, admin, db)
	registerConfigRoutes(mux, admin, audit, db)
	registerServiceRoutes(mux, worker, admin, audit, db)
}

// registerNodeRoutes expoe a identidade deste no na malha.
func registerNodeRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB) {
	mux.HandleFunc("GET /api/dns/node", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		cfg, err := dnsconfig.Load(r.Context(), db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		fingerprint, err := peers.LocalFingerprint(r.Context(), db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		nodeName := strings.TrimSpace(cfg[dnsconfig.KeyNodeName])
		if nodeName == "" {
			nodeName = "este-servidor"
		}
		response := map[string]any{
			"nodeName":    nodeName,
			"fingerprint": fingerprint,
			"domains":     peers.ParseList(cfg[dnsconfig.KeyDomains]),
			"port":        dnsconfig.DiscoverPort(),
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	}))
}

// registerConfigRoutes le e grava a configuracao do dns-provider.
func registerConfigRoutes(mux *http.ServeMux, admin *auth.Administrator, audit *audit.Client, db *sql.DB) {
	mux.HandleFunc("GET /api/dns/config", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		cfg, err := dnsconfig.Load(r.Context(), db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		peers, err := peers.LoadConfigured(r.Context(), db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		cfg["DISCOVER_CONFIGURED_PEERS"] = strings.Join(peers, ",")
		// DISCOVER_PORT segue vindo do ambiente (porta de infraestrutura),
		// mas continua no mesmo payload para o frontend nao precisar saber
		// de onde cada valor vem.
		cfg["DISCOVER_PORT"] = dnsconfig.DiscoverPort()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(cfg)
	}))

	mux.HandleFunc("PATCH /api/dns/config", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var cfg map[string]string
		if err := json.NewDecoder(r.Body).Decode(&cfg); err != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		if tlds, ok := cfg[dnsconfig.KeyLocalTLDs]; ok {
			if err := dnsconfig.ValidateLocalTLDs(tlds); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
		if visible, ok := cfg[dnsconfig.KeyVisible]; ok && visible != "true" && visible != "false" {
			http.Error(w, "DISCOVER_VISIBLE deve ser true ou false", http.StatusBadRequest)
			return
		}
		if mode, ok := cfg[dnsconfig.KeyMeshMode]; ok && !meshmode.Valid(mode) {
			http.Error(w, "MESH_MODE deve ser both, receive, send ou off", http.StatusBadRequest)
			return
		}
		if domains, ok := cfg[dnsconfig.KeyDomains]; ok {
			if err := dnsconfig.ValidateDomains(domains); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
		if raw, ok := cfg["DISCOVER_CONFIGURED_PEERS"]; ok {
			addresses, err := peers.NormalizeAddresses(peers.ParseList(raw))
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if err := peers.ReplaceConfigured(r.Context(), db, addresses); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			delete(cfg, "DISCOVER_CONFIGURED_PEERS")
		}
		if raw, ok := cfg["DISCOVER_PEERS"]; ok {
			addresses, err := peers.NormalizeAddresses(peers.ParseList(raw))
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if err := peers.ReplaceConfigured(r.Context(), db, addresses); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			delete(cfg, "DISCOVER_PEERS")
		}
		// DISCOVER_PORT nao e editavel pelo painel (vem do compose); ignora
		// em vez de recusar o PATCH inteiro, para um payload antigo do
		// frontend nao quebrar o salvamento das outras chaves.
		delete(cfg, "DISCOVER_PORT")
		if len(cfg) > 0 {
			if err := dnsconfig.Save(r.Context(), db, cfg); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "config_changed", username, map[string]any{"section": "dns"})
		w.WriteHeader(http.StatusNoContent)
	}))
}

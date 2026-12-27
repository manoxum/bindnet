// Package panel expoe a configuracao, o estado e os logs do hotspot no painel.
package panel

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/devices"
	"bindnet/backend/internal/hotspot/lifecycle"
	"bindnet/backend/internal/hotspot/store/settings"
	"bindnet/backend/internal/workerapi"
)

func RegisterRoutes(mux *http.ServeMux, worker *workerapi.Client, admin *auth.Administrator, audit *audit.Client, db *sql.DB) {
	mux.HandleFunc("GET /api/hotspot/config", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		config, err := settings.Get(r.Context(), db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(config)
	}))

	mux.HandleFunc("PATCH /api/hotspot/config", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var config map[string]string
		if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		if err := settings.Save(r.Context(), db, config); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "config_changed", username, map[string]any{"section": "hotspot"})
		w.WriteHeader(http.StatusNoContent)
	}))

	// Redes Wi-Fi visiveis, para o seletor da "rede ancora" (ver
	// WIFI_ANCHOR_SSID em store/settings/config.go). O worker le o
	// cache do NetworkManager e nunca forca varredura - um scan ativo
	// com o AP no ar interrompe o beacon e chega a derrubar clientes.
	mux.HandleFunc("GET /api/hotspot/wifi-scan", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var networks json.RawMessage
		if err := worker.Call(r.Context(), http.MethodGet, "/network/wifi-scan", nil, &networks); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(networks)
	}))

	mux.HandleFunc("GET /api/hotspot/interfaces", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var interfaces json.RawMessage
		if err := worker.Call(r.Context(), http.MethodGet, "/network/interfaces", nil, &interfaces); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(interfaces)
	}))

	mux.HandleFunc("GET /api/hotspot/status", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var status struct {
			Running   bool   `json:"running"`
			Status    string `json:"status"`
			StartedAt string `json:"startedAt"`
		}
		if err := worker.Call(r.Context(), http.MethodGet, "/hotspot/status", nil, &status); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}

		response := map[string]any{
			"running":   status.Running,
			"status":    status.Status,
			"startedAt": status.StartedAt,
		}
		if status.Running {
			var logs strings.Builder
			if err := worker.CallText(r.Context(), "/containers/hotspot/logs?tail=200", &logs); err == nil {
				channel, band := parseHotspotChannelBand(logs.String())
				if channel != "" {
					response["channel"] = channel
				}
				if band != "" {
					response["band"] = band
				}
				if internetInterface := parseHotspotInternetInterface(logs.String()); internetInterface != "" {
					response["internetInterface"] = internetInterface
				}
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	}))

	mux.HandleFunc("GET /api/hotspot/clients", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		clients, err := devices.ListEnriched(r, db, worker)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(clients)
	}))

	lifecycle.RegisterRoutes(mux, worker, admin, audit, db)
	registerLogsRoutes(mux, worker, admin, audit, db)
	lifecycle.RegisterUplinkRoute(mux, admin, audit, db)
	lifecycle.RegisterAutostartRoutes(mux, admin, audit, db)
}

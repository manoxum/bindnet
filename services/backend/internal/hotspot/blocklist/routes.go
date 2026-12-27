// Package blocklist trata do bloqueio manual de dispositivos.
package blocklist

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/connected"
	"bindnet/backend/internal/workerapi"
)

type hotspotBlockRequest struct {
	MAC  string `json:"mac"`
	Note string `json:"note,omitempty"`
	// Mode: "deauth" (padrao) derruba o dispositivo do Wi-Fi (hostapd);
	// "traffic" so bloqueia o trafego via iptables, dispositivo continua
	// conectado. Ver applyLiveBlockForMode.
	Mode string `json:"mode,omitempty"`
}

func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client) {
	mux.HandleFunc("GET /api/hotspot/blocklist", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		devices, err := listHotspotBlockedDevices(db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(devices)
	}))

	mux.HandleFunc("POST /api/hotspot/blocklist", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var req hotspotBlockRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		mac, err := connected.NormalizeMAC(req.MAC)
		if err != nil {
			http.Error(w, "mac invalido", http.StatusBadRequest)
			return
		}
		mode := strings.TrimSpace(req.Mode)
		if mode == "" {
			mode = "deauth"
		}
		if mode != "deauth" && mode != "traffic" {
			http.Error(w, "campo 'mode' deve ser 'deauth' ou 'traffic'", http.StatusBadRequest)
			return
		}
		device, err := upsertHotspotBlockedDevice(db, mac, strings.TrimSpace(req.Note), mode)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		applyLiveBlockForMode(r.Context(), db, worker, mac, mode, true)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(device)
	}))

	mux.HandleFunc("DELETE /api/hotspot/blocklist/{mac}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		mac, err := connected.NormalizeMAC(r.PathValue("mac"))
		if err != nil {
			http.Error(w, "mac invalido", http.StatusBadRequest)
			return
		}
		mode, found, err := BlockedMode(db, mac)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := deleteHotspotBlockedDevice(db, mac); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if found {
			applyLiveBlockForMode(r.Context(), db, worker, mac, mode, false)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
}

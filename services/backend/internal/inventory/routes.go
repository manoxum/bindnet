package inventory

import (
	"database/sql"
	"encoding/json"
	"net"
	"net/http"
	"strings"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/workerapi"
)

func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, aud *audit.Client) {
	mux.HandleFunc("GET /api/inventory/devices", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		devices, err := listDevices(r.Context(), db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, devices)
	}))

	mux.HandleFunc("PATCH /api/inventory/devices/{mac}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		mac, ok := pathMAC(w, r)
		if !ok {
			return
		}
		var req struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil || len(req.Name) > 80 {
			http.Error(w, "nome invalido (max. 80 caracteres)", http.StatusBadRequest)
			return
		}
		found, err := rename(r.Context(), db, mac, strings.TrimSpace(req.Name))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !found {
			http.Error(w, "dispositivo nao encontrado", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	mux.HandleFunc("DELETE /api/inventory/devices/{mac}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		mac, ok := pathMAC(w, r)
		if !ok {
			return
		}
		if err := remove(r.Context(), db, mac); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	mux.HandleFunc("POST /api/inventory/devices/{mac}/wake", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		mac, ok := pathMAC(w, r)
		if !ok {
			return
		}
		if err := worker.Call(r.Context(), http.MethodPost, "/lan/wake", map[string]string{"mac": mac}, nil); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "lan_device_wake", username, map[string]any{"mac": mac})
		w.WriteHeader(http.StatusNoContent)
	}))
}

func pathMAC(w http.ResponseWriter, r *http.Request) (string, bool) {
	hw, err := net.ParseMAC(r.PathValue("mac"))
	if err != nil || len(hw) != 6 {
		http.Error(w, "MAC invalido", http.StatusBadRequest)
		return "", false
	}
	return strings.ToLower(hw.String()), true
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

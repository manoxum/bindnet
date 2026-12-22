package hotspot

import (
	"database/sql"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"time"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/workerapi"
)

// RegisterHotspotImpairmentRoutes expoe a simulacao de rede ma. Ativar ou
// limpar reaplica o shaping do dispositivo na hora; a expiracao e aplicada
// pelo ciclo de reconciliacao (15s).
func RegisterHotspotImpairmentRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, aud *audit.Client) {
	mux.HandleFunc("GET /api/hotspot/devices/{mac}/impairment", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		mac, ok := impairmentMAC(w, r)
		if !ok {
			return
		}
		imp, err := activeDeviceImpairment(db, mac)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]any{"impairment": imp})
	}))

	mux.HandleFunc("PUT /api/hotspot/devices/{mac}/impairment", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		mac, ok := impairmentMAC(w, r)
		if !ok {
			return
		}
		var req struct {
			deviceImpairment
			DurationMinutes int `json:"durationMinutes"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&req); err != nil || !req.valid() ||
			req.DurationMinutes < 1 || req.DurationMinutes > 1440 {
			http.Error(w, "simulacao invalida (atraso 0-5000ms, variacao <= atraso, perda 0-100%, duracao 1-1440 min)", http.StatusBadRequest)
			return
		}
		if err := saveDeviceImpairment(db, mac, req.deviceImpairment, time.Duration(req.DurationMinutes)*time.Minute); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		applyDeviceShapingLive(r.Context(), db, worker, mac)
		username, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "device_impairment_set", username, map[string]any{
			"mac": mac, "delayMs": req.DelayMs, "lossPercent": req.LossPercent, "minutes": req.DurationMinutes,
		})
		w.WriteHeader(http.StatusNoContent)
	}))

	mux.HandleFunc("DELETE /api/hotspot/devices/{mac}/impairment", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		mac, ok := impairmentMAC(w, r)
		if !ok {
			return
		}
		if err := clearDeviceImpairment(db, mac); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		applyDeviceShapingLive(r.Context(), db, worker, mac)
		username, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "device_impairment_cleared", username, map[string]any{"mac": mac})
		w.WriteHeader(http.StatusNoContent)
	}))
}

func impairmentMAC(w http.ResponseWriter, r *http.Request) (string, bool) {
	hw, err := net.ParseMAC(r.PathValue("mac"))
	if err != nil || len(hw) != 6 {
		http.Error(w, "MAC invalido", http.StatusBadRequest)
		return "", false
	}
	return strings.ToLower(hw.String()), true
}

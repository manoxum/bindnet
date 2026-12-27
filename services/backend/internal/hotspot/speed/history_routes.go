package speed

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/connected"
)

// validSpeedHistoryWindows: 1/5/10/15/30 min, 1/6/12h, 1 dia - mesmas
// opcoes do seletor de janela em DeviceSpeedChart.tsx/
// HotspotGlobalSpeedPanel.tsx.
var validSpeedHistoryWindows = map[int]bool{
	1: true, 5: true, 10: true, 15: true, 30: true,
	60: true, 360: true, 720: true, 1440: true,
}

func RegisterHistoryRoutes(mux *http.ServeMux, admin *auth.Administrator, speedHistory *HistoryStore) {
	mux.HandleFunc("GET /api/hotspot/devices/{mac}/speed-history", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		mac, err := connected.NormalizeMAC(r.PathValue("mac"))
		if err != nil {
			http.Error(w, "mac invalido", http.StatusBadRequest)
			return
		}
		minutes := 15
		if raw := r.URL.Query().Get("minutes"); raw != "" {
			parsed, convErr := parseSpeedHistoryWindow(raw)
			if convErr != nil {
				http.Error(w, "parametro 'minutes' invalido (use 1, 5, 10, 15, 30, 60, 360, 720 ou 1440)", http.StatusBadRequest)
				return
			}
			minutes = parsed
		}
		samples := speedHistory.snapshot(mac, time.Duration(minutes)*time.Minute)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(samples)
	}))

	mux.HandleFunc("GET /api/hotspot/limits/global/speed-history", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		minutes := 15
		if raw := r.URL.Query().Get("minutes"); raw != "" {
			parsed, convErr := parseSpeedHistoryWindow(raw)
			if convErr != nil {
				http.Error(w, "parametro 'minutes' invalido (use 1, 5, 10, 15, 30, 60, 360, 720 ou 1440)", http.StatusBadRequest)
				return
			}
			minutes = parsed
		}
		samples := speedHistory.snapshot(GlobalKey, time.Duration(minutes)*time.Minute)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(samples)
	}))
}

var errInvalidSpeedHistoryWindow = errors.New("janela invalida")

func parseSpeedHistoryWindow(raw string) (int, error) {
	minutes, err := strconv.Atoi(raw)
	if err != nil {
		return 0, err
	}
	if !validSpeedHistoryWindows[minutes] {
		return 0, errInvalidSpeedHistoryWindow
	}
	return minutes, nil
}

package hotspot

import (
	"database/sql"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/devices"
	"bindnet/backend/internal/hotspot/profiles"
	"bindnet/backend/internal/hotspot/speed"
	"bindnet/backend/internal/hotspot/usage"
	"bindnet/backend/internal/workerapi"
)

// DeviceSpeedHistoryStore guarda em memoria o historico recente de velocidade.
type DeviceSpeedHistoryStore = speed.HistoryStore

// NewDeviceSpeedHistoryStore cria o historico, partilhado entre a amostragem e as rotas.
func NewDeviceSpeedHistoryStore() *DeviceSpeedHistoryStore {
	return speed.NewHistoryStore()
}

// RegisterHotspotDeviceRoutes regista a identificacao dos dispositivos.
func RegisterHotspotDeviceRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client) {
	devices.RegisterRoutes(mux, admin, db, worker)
}

// RegisterHotspotDeviceHistoryRoutes regista os dispositivos ja vistos.
func RegisterHotspotDeviceHistoryRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client) {
	devices.RegisterHistoryRoutes(mux, admin, db, worker)
}

// RegisterHotspotDeviceLimitRoutes regista os limites proprios de um dispositivo.
func RegisterHotspotDeviceLimitRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client) {
	profiles.RegisterDeviceLimitRoutes(mux, admin, db, worker)
}

// RegisterHotspotProfileRoutes regista os perfis.
func RegisterHotspotProfileRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	profiles.RegisterRoutes(mux, admin, db, worker, audit)
}

// RegisterHotspotStatsRoutes regista a velocidade ao vivo.
func RegisterHotspotStatsRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client) {
	speed.RegisterStatsRoutes(mux, admin, db, worker)
}

// RegisterHotspotDeviceSpeedHistoryRoutes regista o historico de velocidade.
func RegisterHotspotDeviceSpeedHistoryRoutes(mux *http.ServeMux, admin *auth.Administrator, store *DeviceSpeedHistoryStore) {
	speed.RegisterHistoryRoutes(mux, admin, store)
}

// RegisterHotspotDailyUsageRoutes regista o consumo diario.
func RegisterHotspotDailyUsageRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB) {
	usage.RegisterDailyRoutes(mux, admin, db)
}

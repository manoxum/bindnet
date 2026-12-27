package profiles

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/connected"
	"bindnet/backend/internal/hotspot/credit"
	"bindnet/backend/internal/hotspot/isolation"
	"bindnet/backend/internal/hotspot/shaping"
	"bindnet/backend/internal/hotspot/store/profilestore"
	"bindnet/backend/internal/workerapi"
)

type hotspotDeviceProfileRequest struct {
	ProfileID string `json:"profileId"`
}

// registerDeviceProfileRoute atribui um perfil a um dispositivo.
func registerDeviceProfileRoute(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	mux.HandleFunc("PATCH /api/hotspot/devices/{mac}/profile", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		mac, err := connected.NormalizeMAC(r.PathValue("mac"))
		if err != nil {
			http.Error(w, "mac invalido", http.StatusBadRequest)
			return
		}
		var req hotspotDeviceProfileRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ProfileID == "" {
			http.Error(w, "campo 'profileId' obrigatorio", http.StatusBadRequest)
			return
		}
		if _, found, err := profilestore.GetProfile(db, req.ProfileID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		} else if !found {
			http.Error(w, "perfil nao encontrado", http.StatusBadRequest)
			return
		}
		if err := assignDeviceProfile(db, mac, req.ProfileID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		shaping.ApplyDeviceLive(r.Context(), db, worker, mac)
		// O perfil efetivo do dispositivo mudou - as regras de
		// isolamento baseadas em perfil valem/deixam de valer pra ele.
		isolation.ApplyLive(r.Context(), db, worker)
		if _, err := credit.SyncFromProfile(r.Context(), db, worker, mac); err != nil {
			// best-effort - o vinculo ja foi persistido, so a
			// sincronizacao imediata do credito falhou (ex.: worker
			// inacessivel); o proximo ciclo de reconciliacao cobre isso.
			log.Printf("[backend] perfil do dispositivo %s persistido, mas sincronizacao de credito falhou: %v", mac, err)
		}
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "device_profile_assigned", username, map[string]any{"mac": mac, "profileId": req.ProfileID})
		w.WriteHeader(http.StatusNoContent)
	}))
}

// assignDeviceProfile so toca a coluna profile_id - mesmo idioma de
// devicestore.RecordDeviceSeen (store/devicestore/known.go), nunca sobrescreve
// vendor/device_name/os_name/alias/confidence.
func assignDeviceProfile(db *sql.DB, mac, profileID string) error {
	_, err := db.Exec(`
		INSERT INTO hotspot_device_info (mac_address, profile_id)
		VALUES ($1, $2)
		ON CONFLICT (mac_address) DO UPDATE SET profile_id = EXCLUDED.profile_id
	`, mac, profileID)
	return err
}

package profiles

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/connected"
	"bindnet/backend/internal/hotspot/shaping"
	"bindnet/backend/internal/hotspot/store/limitstore"
	"bindnet/backend/internal/hotspot/store/profilestore"
	"bindnet/backend/internal/workerapi"
)

// hotspotDeviceLimitsResponse e a resposta do GET - sempre os limites
// EFETIVOS (herdados do perfil, ou o override proprio do dispositivo
// quando o perfil e "custom" - ver profilestore.EffectiveDeviceLimits), acompanhados
// do nome/tipo do perfil vinculado para o frontend decidir se mostra um
// resumo so-leitura ("herdado do perfil X") ou o formulario editavel
// (so quando ProfileLimitType == "custom").
type hotspotDeviceLimitsResponse struct {
	limitstore.Limits
	ProfileName      string               `json:"profileName"`
	ProfileLimitType limitstore.LimitType `json:"profileLimitType"`
}

func RegisterDeviceLimitRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client) {
	mux.HandleFunc("GET /api/hotspot/devices/{mac}/limits", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		mac, err := connected.NormalizeMAC(r.PathValue("mac"))
		if err != nil {
			http.Error(w, "mac invalido", http.StatusBadRequest)
			return
		}
		limits, err := profilestore.EffectiveDeviceLimits(db, mac)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		profileID, err := profilestore.DeviceProfileID(db, mac)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		profile, _, err := profilestore.GetProfile(db, profileID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(hotspotDeviceLimitsResponse{
			Limits:           limits,
			ProfileName:      profile.Name,
			ProfileLimitType: profile.LimitType,
		})
	}))

	mux.HandleFunc("PATCH /api/hotspot/devices/{mac}/limits", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		mac, err := connected.NormalizeMAC(r.PathValue("mac"))
		if err != nil {
			http.Error(w, "mac invalido", http.StatusBadRequest)
			return
		}
		var limits limitstore.Limits
		if err := json.NewDecoder(r.Body).Decode(&limits); err != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		if limits.LimitType != "" && !limitstore.IsValidLimitType(limits.LimitType, false) {
			http.Error(w, "campo 'limitType' invalido", http.StatusBadRequest)
			return
		}
		profileID, err := profilestore.DeviceProfileID(db, mac)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		profile, _, err := profilestore.GetProfile(db, profileID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if profile.LimitType != limitstore.LimitTypeCustom {
			http.Error(w, "so e possivel definir um limite proprio quando o perfil vinculado e 'customizado'", http.StatusConflict)
			return
		}
		if err := limitstore.UpsertDeviceLimits(db, mac, limits); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		shaping.ApplyDeviceLive(r.Context(), db, worker, mac)
		w.WriteHeader(http.StatusNoContent)
	}))
}

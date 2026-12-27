// Package timelimit trata do limite por tempo: rotas, recarga, sincronizacao com o perfil e debito.
package timelimit

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/connected"
	"bindnet/backend/internal/hotspot/store/limitstore"
	"bindnet/backend/internal/hotspot/store/profilestore"
	"bindnet/backend/internal/hotspot/timelimit/budget"
	"bindnet/backend/internal/workerapi"
)

type hotspotTimeResponse struct {
	Enabled         bool    `json:"enabled"`
	Mode            string  `json:"mode"`
	BalanceSeconds  int64   `json:"balanceSeconds"`
	RechargeSeconds *int64  `json:"rechargeSeconds"`
	RechargePeriod  *string `json:"rechargePeriod"`
	PlafondSeconds  *int64  `json:"plafondSeconds"`
	NextRechargeAt  *string `json:"nextRechargeAt"`
	DeadlineAt      *string `json:"deadlineAt"`
	BlockedByTime   bool    `json:"blockedByTime"`
}

type hotspotTimeRechargeRequest struct {
	AmountSeconds int64 `json:"amountSeconds"`
}

func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	mux.HandleFunc("GET /api/hotspot/devices/{mac}/time", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		mac, err := connected.NormalizeMAC(r.PathValue("mac"))
		if err != nil {
			http.Error(w, "mac invalido", http.StatusBadRequest)
			return
		}
		t, err := budget.EnsureAccount(db, mac)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeDeviceTimeResponse(w, db, mac, t)
	}))

	mux.HandleFunc("PATCH /api/hotspot/devices/{mac}/time", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		mac, err := connected.NormalizeMAC(r.PathValue("mac"))
		if err != nil {
			http.Error(w, "mac invalido", http.StatusBadRequest)
			return
		}
		var req budget.Policy
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		if req.Mode != nil && !limitstore.IsValidTimeMode(*req.Mode) {
			http.Error(w, "modo de tempo invalido", http.StatusBadRequest)
			return
		}
		if err := budget.SavePolicy(db, mac, req); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		t, err := budget.EnsureAccount(db, mac)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeDeviceTimeResponse(w, db, mac, t)
	}))

	mux.HandleFunc("POST /api/hotspot/devices/{mac}/time/recharge", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		mac, err := connected.NormalizeMAC(r.PathValue("mac"))
		if err != nil {
			http.Error(w, "mac invalido", http.StatusBadRequest)
			return
		}
		var req hotspotTimeRechargeRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.AmountSeconds <= 0 {
			http.Error(w, "campo 'amountSeconds' deve ser positivo", http.StatusBadRequest)
			return
		}
		t, err := applyManualTimeRecharge(r.Context(), db, worker, mac, req.AmountSeconds)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "device_time_recharged", username, map[string]any{"mac": mac, "amountSeconds": req.AmountSeconds})
		writeDeviceTimeResponse(w, db, mac, t)
	}))
}

func writeDeviceTimeResponse(w http.ResponseWriter, db *sql.DB, mac string, t budget.Account) {
	limits, err := profilestore.EffectiveDeviceLimits(db, mac)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(timeResponse(t, limits.LimitType))
}

// timeResponse monta a resposta publica - Enabled derivado do limitstore.LimitType
// efetivo (nunca da coluna "enabled", vestigial igual em credito).
func timeResponse(t budget.Account, effectiveType limitstore.LimitType) hotspotTimeResponse {
	response := hotspotTimeResponse{
		Enabled:         effectiveType == limitstore.LimitTypeTime,
		Mode:            t.Mode,
		BalanceSeconds:  t.BalanceSeconds,
		RechargeSeconds: t.RechargeSeconds,
		RechargePeriod:  t.RechargePeriod,
		PlafondSeconds:  t.PlafondSeconds,
		BlockedByTime:   t.BlockedByTime,
	}
	if t.NextRechargeAt != nil {
		formatted := t.NextRechargeAt.Format(time.RFC3339)
		response.NextRechargeAt = &formatted
	}
	if t.DeadlineAt != nil {
		formatted := t.DeadlineAt.Format(time.RFC3339)
		response.DeadlineAt = &formatted
	}
	return response
}

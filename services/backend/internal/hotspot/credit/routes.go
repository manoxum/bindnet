// Package credit trata do limite por credito: rotas, recarga, sincronizacao com o perfil e debito.
package credit

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/connected"
	"bindnet/backend/internal/hotspot/credit/ledger"
	"bindnet/backend/internal/hotspot/store/limitstore"
	"bindnet/backend/internal/hotspot/store/profilestore"
	"bindnet/backend/internal/workerapi"
)

type Response struct {
	Enabled             bool    `json:"enabled"`
	BalanceBytes        int64   `json:"balanceBytes"`
	RechargeAmountBytes *int64  `json:"rechargeAmountBytes"`
	RechargePeriod      *string `json:"rechargePeriod"`
	PlafondBytes        *int64  `json:"plafondBytes"`
	NextRechargeAt      *string `json:"nextRechargeAt"`
	BlockedByCredit     bool    `json:"blockedByCredit"`
}

type hotspotCreditRechargeRequest struct {
	AmountBytes int64 `json:"amountBytes"`
}

func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	mux.HandleFunc("GET /api/hotspot/devices/{mac}/credit", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		mac, err := connected.NormalizeMAC(r.PathValue("mac"))
		if err != nil {
			http.Error(w, "mac invalido", http.StatusBadRequest)
			return
		}
		credit, err := ledger.EnsureAccount(db, mac)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		limits, err := profilestore.EffectiveDeviceLimits(db, mac)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(NewResponse(credit, limits.LimitType))
	}))

	mux.HandleFunc("PATCH /api/hotspot/devices/{mac}/credit", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		mac, err := connected.NormalizeMAC(r.PathValue("mac"))
		if err != nil {
			http.Error(w, "mac invalido", http.StatusBadRequest)
			return
		}
		var req ledger.Policy
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		if err := ledger.SavePolicy(db, mac, req); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	mux.HandleFunc("POST /api/hotspot/devices/{mac}/credit/recharge", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		mac, err := connected.NormalizeMAC(r.PathValue("mac"))
		if err != nil {
			http.Error(w, "mac invalido", http.StatusBadRequest)
			return
		}
		var req hotspotCreditRechargeRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.AmountBytes <= 0 {
			http.Error(w, "campo 'amountBytes' deve ser positivo", http.StatusBadRequest)
			return
		}
		credit, err := applyManualRecharge(r.Context(), db, worker, mac, req.AmountBytes)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		limits, err := profilestore.EffectiveDeviceLimits(db, mac)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "device_credit_recharged", username, map[string]any{"mac": mac, "amountBytes": req.AmountBytes})
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(NewResponse(credit, limits.LimitType))
	}))
}

// NewResponse monta a resposta publica do credito - Enabled e
// sempre derivado do limitstore.LimitType efetivo do dispositivo (nunca da coluna
// "enabled" gravada em hotspot_device_credit, que ficou vestigial - ver
// profiles/device_limit_routes.go e SyncFromProfile).
func NewResponse(credit ledger.Account, effectiveType limitstore.LimitType) Response {
	response := Response{
		Enabled:             effectiveType == limitstore.LimitTypeCredit,
		BalanceBytes:        credit.BalanceBytes,
		RechargeAmountBytes: credit.RechargeAmountBytes,
		RechargePeriod:      credit.RechargePeriod,
		PlafondBytes:        credit.PlafondBytes,
		BlockedByCredit:     credit.BlockedByCredit,
	}
	if credit.NextRechargeAt != nil {
		formatted := credit.NextRechargeAt.Format(time.RFC3339)
		response.NextRechargeAt = &formatted
	}
	return response
}

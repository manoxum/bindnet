// Package portal e o portal do cliente: estado, vouchers e mensagens.
//
// portal/routes.go expoe as unicas rotas do hotspot que nao exigem
// sessao autenticada - a pagina de autoatendimento que um dispositivo
// conectado ao Wi-Fi acessa sozinho (sem login) para ver seu
// saldo/cota e resgatar um voucher. Mesmo precedente de
// GET /api/mesh/ca (services/backend/certificates.go): uma excecao
// deliberada e restrita, nunca uma rota generica sem protecao. O MAC
// do chamador nunca vem do corpo/query - e sempre resolvido no
// servidor a partir do IP de origem, cruzado com a lista de clientes
// ao vivo do worker (mesma funcao ja usada por todo o resto do
// hotspot, connected.List).
package portal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/hotspot/credit"
	"bindnet/backend/internal/hotspot/credit/ledger"
	"bindnet/backend/internal/hotspot/store/limitstore"
	"bindnet/backend/internal/hotspot/vouchers"
	"bindnet/backend/internal/workerapi"
)

type hotspotPortalRedeemRequest struct {
	Code string `json:"code"`
}

func RegisterRoutes(mux *http.ServeMux, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	mux.HandleFunc("GET /api/hotspot/portal/me", func(w http.ResponseWriter, r *http.Request) {
		mac, err := resolvePortalMAC(r.Context(), r, db, worker)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		response, err := portalMeResponse(r.Context(), db, worker, mac)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	})

	mux.HandleFunc("POST /api/hotspot/portal/vouchers/redeem", func(w http.ResponseWriter, r *http.Request) {
		mac, err := resolvePortalMAC(r.Context(), r, db, worker)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		var req hotspotPortalRedeemRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Code) == "" {
			http.Error(w, "campo 'code' obrigatorio", http.StatusBadRequest)
			return
		}
		account, err := redeemPortalVoucher(r.Context(), db, worker, audit, req.Code, mac)
		if errors.Is(err, vouchers.ErrInvalid) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		// vouchers.Redeem ja forca o dispositivo para o tipo credito (ver
		// vouchers/routes.go) - sem necessidade de reler profilestore.EffectiveDeviceLimits.
		_ = json.NewEncoder(w).Encode(credit.NewResponse(account, limitstore.LimitTypeCredit))
	})

	mux.HandleFunc("GET /api/hotspot/portal/credit/history", func(w http.ResponseWriter, r *http.Request) {
		mac, err := resolvePortalMAC(r.Context(), r, db, worker)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		entries, err := ledger.ListHistory(db, mac, ledger.HistoryLimit)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(entries)
	})

	registerHotspotPortalMessageRoutes(mux, db, worker)
}

func redeemPortalVoucher(ctx context.Context, db *sql.DB, worker *workerapi.Client, audit *audit.Client, code, mac string) (ledger.Account, error) {
	account, err := vouchers.Redeem(ctx, db, worker, strings.TrimSpace(code), mac)
	if err == nil {
		audit.Record(ctx, "voucher_redeemed", mac, map[string]any{"code": code})
	}
	return account, err
}

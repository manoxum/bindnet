// credit/history_routes.go grava e le a conta corrente de credito por
// dispositivo (recarga manual, recarga automatica, resgate de voucher
// e sessoes, ativas ou encerradas, como debito) - tudo no Postgres. O
// debito bruto por ciclo de reconciliacao (alto volume) mora no Mongo
// com TTL (ver store/credittrace/trace.go) e so aparece agregado por
// sessao aqui (ver listSessionMovements em sessions/routes.go) - o
// extrato detalhado de uma sessao especifica fica atras do clique em
// GET .../sessions/{id}/consumption.
package credit

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/connected"
	"bindnet/backend/internal/hotspot/credit/ledger"
)

func RegisterHistoryRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB) {
	mux.HandleFunc("GET /api/hotspot/devices/{mac}/credit/history", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		mac, err := connected.NormalizeMAC(r.PathValue("mac"))
		if err != nil {
			http.Error(w, "mac invalido", http.StatusBadRequest)
			return
		}
		entries, err := ledger.ListHistory(db, mac, ledger.HistoryLimit)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(entries)
	}))
}

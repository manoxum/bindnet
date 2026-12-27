// Package sessions expoe a sessao de ligacao de cada dispositivo.
//
// sessions/routes.go controla o ciclo conectado/desconectado de cada
// dispositivo no hotspot (Postgres, tabela hotspot_device_sessions) -
// uma sessao nasce quando o MAC aparece na lista de clientes ao vivo e
// fecha quando some dela (ver reconcileHotspotOnce em
// reconcile/loop.go). total_bytes e incrementado a cada ciclo de
// reconciliacao com o trafego real do dispositivo (deltaDown+deltaUp
// de trafficstore.RecordDeviceUsage), independente de ter credito habilitado -
// debitar saldo de credito (so quando habilitado, ver
// credit.ReconcileDevice) e uma consequencia separada, que tambem grava
// o trace bruto no Mongo (hotspot_credit_debits, ver
// store/credittrace/trace.go, com TTL). O total consolidado da sessao
// continua no Postgres mesmo depois do trace expirar, com bem menos
// linhas escritas do que gravar um trace por ciclo de reconciliacao.
// Toda sessao (aberta ou encerrada, com ou sem consumo) entra como
// linha de debito na conta corrente de credito (ver
// listSessionMovements, consumido por credit/history_routes.go).
package sessions

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/connected"
	"bindnet/backend/internal/hotspot/store/credittrace"
	"bindnet/backend/internal/hotspot/store/sessionstore"
)

// RegisterRoutes expoe so o detalhe de consumo de uma
// sessao (a lista de sessoes em si aparece embutida na conta corrente
// de credito, ver GET .../credit/history em credit/history_routes.go).
func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, creditTrace *credittrace.Client) {
	mux.HandleFunc("GET /api/hotspot/devices/{mac}/sessions/{id}/consumption", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		mac, err := connected.NormalizeMAC(r.PathValue("mac"))
		if err != nil {
			http.Error(w, "mac invalido", http.StatusBadRequest)
			return
		}
		sessionID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			http.Error(w, "id de sessao invalido", http.StatusBadRequest)
			return
		}
		session, err := sessionstore.GetDeviceSession(db, mac, sessionID)
		if err == sql.ErrNoRows {
			http.Error(w, "sessao nao encontrada", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		var until *time.Time
		if session.EndedAt.Valid {
			until = &session.EndedAt.Time
		}
		entries, err := creditTrace.ListDebits(r.Context(), mac, &session.StartedAt, until, 0)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(entries)
	}))
}

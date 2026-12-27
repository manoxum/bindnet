package hotspot

import (
	"context"
	"database/sql"
	"time"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/hotspot/content/blocklists"
	"bindnet/backend/internal/hotspot/lifecycle"
	"bindnet/backend/internal/hotspot/reconcile"
	"bindnet/backend/internal/hotspot/speed"
	"bindnet/backend/internal/hotspot/store/credittrace"
	"bindnet/backend/internal/hotspot/usage"
	"bindnet/backend/internal/hotspot/usage/sampling"
	"bindnet/backend/internal/workerapi"
)

// LiveClient e um cliente do hotspot ligado agora (MAC normalizado + IP).
type LiveClient = reconcile.LiveClient

// RegisterReconcileHook regista uma funcao chamada em todo ciclo (15 s) com o
// hotspot no ar.
func RegisterReconcileHook(hook func(ctx context.Context, iface string, clients []LiveClient)) {
	reconcile.RegisterHook(hook)
}

// AutoStartHotspotOnBoot liga o hotspot no arranque, se o operador o pediu.
func AutoStartHotspotOnBoot(db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	lifecycle.AutoStartOnBoot(db, worker, audit)
}

// StartHotspotReconciliationLoop corre para sempre a reconciliacao.
func StartHotspotReconciliationLoop(db *sql.DB, worker *workerapi.Client, audit *audit.Client, interval time.Duration) {
	reconcile.StartLoop(db, worker, audit, interval)
}

// StartHotspotUsageSamplingLoop corre para sempre a amostragem de trafego.
func StartHotspotUsageSamplingLoop(db *sql.DB, worker *workerapi.Client, creditTrace *credittrace.Client, speedHistory *speed.HistoryStore, interval time.Duration) {
	sampling.StartLoop(db, worker, creditTrace, speedHistory, interval)
}

// StartDailyUsageFlushLoop grava periodicamente o consumo diario acumulado.
func StartDailyUsageFlushLoop(ctx context.Context, db *sql.DB, interval time.Duration) {
	usage.StartFlushLoop(ctx, db, interval)
}

// StartContentBlocklistSyncLoop sincroniza periodicamente as listas de conteudo.
func StartContentBlocklistSyncLoop(db *sql.DB, interval time.Duration) {
	blocklists.StartSyncLoop(db, interval)
}

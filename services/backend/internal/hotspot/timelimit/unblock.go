package timelimit

import (
	"context"
	"database/sql"

	"bindnet/backend/internal/hotspot/enforcement"
	"bindnet/backend/internal/hotspot/timelimit/budget"
	"bindnet/backend/internal/workerapi"
)

// unblockTimeIfNeeded desbloqueia ao vivo um device bloqueado por tempo
// (no-op se nao estava) - compartilhado por applyManualTimeRecharge e
// SyncFromProfile, mesmo idioma de credit.UnblockIfNeeded.
func unblockTimeIfNeeded(ctx context.Context, db *sql.DB, worker *workerapi.Client, mac string, t *budget.Account) error {
	if !t.BlockedByTime {
		return nil
	}
	if err := budget.SetBlockedFlag(db, mac, false); err != nil {
		return err
	}
	t.BlockedByTime = false
	enforcement.ApplyTrafficBlock(ctx, db, worker, mac, "", false)
	enforcement.ApplyCaptiveRedirect(ctx, db, worker, mac, false)
	return nil
}

// ClearStaleBlock desfaz um bloqueio por tempo deixado de um
// limitstore.LimitType anterior - chamado quando o device (configurado) nao e mais
// do tipo time, mesmo espirito de quota.ClearStaleBlock. No-op se
// nao havia bloqueio.
func ClearStaleBlock(ctx context.Context, db *sql.DB, worker *workerapi.Client, mac, ip string) error {
	var blocked bool
	err := db.QueryRow(`SELECT blocked_by_time FROM hotspot_device_time WHERE mac_address = $1`, mac).Scan(&blocked)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	if !blocked {
		return nil
	}
	if err := budget.SetBlockedFlag(db, mac, false); err != nil {
		return err
	}
	enforcement.ApplyTrafficBlock(ctx, db, worker, mac, ip, false)
	enforcement.ApplyCaptiveRedirect(ctx, db, worker, mac, false)
	return nil
}

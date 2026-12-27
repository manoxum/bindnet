package timelimit

import (
	"context"
	"database/sql"

	"bindnet/backend/internal/hotspot/timelimit/budget"
	"bindnet/backend/internal/workerapi"
)

// applyManualTimeRecharge soma segundos ao saldo (respeitando o plafond)
// e desbloqueia ao vivo se o device estava bloqueado por tempo e o saldo
// voltou a ser positivo - espelha applyManualRecharge do credito.
func applyManualTimeRecharge(ctx context.Context, db *sql.DB, worker *workerapi.Client, mac string, amountSeconds int64) (budget.Account, error) {
	if _, err := budget.EnsureAccount(db, mac); err != nil {
		return budget.Account{}, err
	}
	t, err := budget.ScanAccount(db.QueryRow(`
		UPDATE hotspot_device_time
		SET balance_seconds = CASE
		        WHEN plafond_seconds IS NOT NULL THEN LEAST(balance_seconds + $2, plafond_seconds)
		        ELSE balance_seconds + $2
		    END,
		    updated_at = CURRENT_TIMESTAMP
		WHERE mac_address = $1
		RETURNING `+budget.AccountColumns, mac, amountSeconds))
	if err != nil {
		return budget.Account{}, err
	}
	if t.BalanceSeconds > 0 {
		if err := unblockTimeIfNeeded(ctx, db, worker, mac, &t); err != nil {
			return t, err
		}
	}
	return t, nil
}

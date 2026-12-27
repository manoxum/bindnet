package credit

import (
	"context"
	"database/sql"

	"bindnet/backend/internal/hotspot/credit/ledger"
	"bindnet/backend/internal/hotspot/enforcement"
	"bindnet/backend/internal/workerapi"
)

// applyManualRecharge soma o valor ao saldo (respeitando o plafond, se
// houver) e desbloqueia ao vivo se o dispositivo estava bloqueado por
// falta de credito e o saldo voltou a ficar positivo. O teto/plafond so
// e ajustado pelo formulario de configuracao (ledger.SavePolicy),
// nunca pela recarga - aqui o valor enviado e sempre um incremento.
func applyManualRecharge(ctx context.Context, db *sql.DB, worker *workerapi.Client, mac string, amountBytes int64) (ledger.Account, error) {
	if _, err := ledger.EnsureAccount(db, mac); err != nil {
		return ledger.Account{}, err
	}
	var credit ledger.Account
	err := db.QueryRow(`
		UPDATE hotspot_device_credit
		SET balance_bytes = CASE
		        WHEN plafond_bytes IS NOT NULL THEN LEAST(balance_bytes + $2, plafond_bytes)
		        ELSE balance_bytes + $2
		    END,
		    updated_at = CURRENT_TIMESTAMP
		WHERE mac_address = $1
		RETURNING mac_address, enabled, balance_bytes, recharge_amount_bytes, recharge_period,
		          plafond_bytes, next_recharge_at, blocked_by_credit, configured
	`, mac, amountBytes).Scan(&credit.MACAddress, &credit.Enabled, &credit.BalanceBytes, &credit.RechargeAmountBytes,
		&credit.RechargePeriod, &credit.PlafondBytes, &credit.NextRechargeAt, &credit.BlockedByCredit, &credit.Configured)
	if err != nil {
		return ledger.Account{}, err
	}
	if err := ledger.RecordHistory(db, mac, "manual_recharge", amountBytes, credit.BalanceBytes); err != nil {
		return ledger.Account{}, err
	}
	if credit.BalanceBytes > 0 {
		if err := UnblockIfNeeded(ctx, db, worker, mac, &credit); err != nil {
			return credit, err
		}
	}
	return credit, nil
}

// UnblockIfNeeded desbloqueia ao vivo um dispositivo que estava
// bloqueado por falta de credito (no-op se nao estava) - compartilhado
// por applyManualRecharge, vouchers.Redeem (vouchers/redeem.go) e
// SyncFromProfile (credit/sync.go).
func UnblockIfNeeded(ctx context.Context, db *sql.DB, worker *workerapi.Client, mac string, credit *ledger.Account) error {
	if !credit.BlockedByCredit {
		return nil
	}
	if err := ledger.Unblock(db, mac); err != nil {
		return err
	}
	credit.BlockedByCredit = false
	enforcement.ApplyTrafficBlock(ctx, db, worker, mac, "", false)
	enforcement.ApplyCaptiveRedirect(ctx, db, worker, mac, false)
	return nil
}

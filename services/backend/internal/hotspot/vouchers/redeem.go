package vouchers

import (
	"context"
	"database/sql"
	"errors"

	"bindnet/backend/internal/hotspot/credit"
	"bindnet/backend/internal/hotspot/credit/ledger"
	"bindnet/backend/internal/hotspot/store/limitstore"
	"bindnet/backend/internal/workerapi"
)

func Redeem(ctx context.Context, db *sql.DB, worker *workerapi.Client, code, mac string) (ledger.Account, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return ledger.Account{}, err
	}
	defer tx.Rollback()

	var amountBytes int64
	err = tx.QueryRowContext(ctx, `
		UPDATE hotspot_vouchers
		SET status = 'redeemed', redeemed_by_mac = $1, redeemed_at = CURRENT_TIMESTAMP
		WHERE code = $2 AND status = 'active'
		RETURNING amount_bytes
	`, mac, code).Scan(&amountBytes)
	if err == sql.ErrNoRows {
		return ledger.Account{}, ErrInvalid
	}
	if err != nil {
		return ledger.Account{}, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO hotspot_device_credit (mac_address, enabled, configured)
		VALUES ($1, true, true)
		ON CONFLICT (mac_address) DO UPDATE SET enabled = true, configured = true
	`, mac); err != nil {
		return ledger.Account{}, err
	}

	// Resgatar um voucher e a unica acao de auto-servico do usuario final
	// (sem acesso ao painel para escolher o tipo de limitacao pela aba de
	// limites) - por isso forca o dispositivo para o tipo "credito" aqui,
	// preservando taxa/cota se ja houver override (ver limitstore.setDeviceLimitType).
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO hotspot_device_limits (mac_address, limit_type)
		VALUES ($1, $2)
		ON CONFLICT (mac_address) DO UPDATE SET limit_type = EXCLUDED.limit_type, updated_at = CURRENT_TIMESTAMP
	`, mac, limitstore.LimitTypeCredit); err != nil {
		return ledger.Account{}, err
	}

	var account ledger.Account
	err = tx.QueryRowContext(ctx, `
		UPDATE hotspot_device_credit
		SET balance_bytes = CASE
		        WHEN plafond_bytes IS NOT NULL THEN LEAST(balance_bytes + $2, plafond_bytes)
		        ELSE balance_bytes + $2
		    END,
		    updated_at = CURRENT_TIMESTAMP
		WHERE mac_address = $1
		RETURNING mac_address, enabled, balance_bytes, recharge_amount_bytes, recharge_period,
		          plafond_bytes, next_recharge_at, blocked_by_credit, configured
	`, mac, amountBytes).Scan(&account.MACAddress, &account.Enabled, &account.BalanceBytes, &account.RechargeAmountBytes,
		&account.RechargePeriod, &account.PlafondBytes, &account.NextRechargeAt, &account.BlockedByCredit, &account.Configured)
	if err != nil {
		return ledger.Account{}, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO hotspot_device_credit_history (mac_address, entry_type, amount_bytes, balance_after_bytes)
		VALUES ($1, 'voucher_redemption', $2, $3)
	`, mac, amountBytes, account.BalanceBytes); err != nil {
		return ledger.Account{}, err
	}

	if err := tx.Commit(); err != nil {
		return ledger.Account{}, err
	}

	if account.BalanceBytes > 0 {
		_ = credit.UnblockIfNeeded(ctx, db, worker, mac, &account)
	}
	return account, nil
}

// ErrInvalid cobre tanto "codigo nao existe" quanto "ja
// foi usado/revogado" de proposito - devolver mensagens diferentes
// daria a quem tenta codigos ao acaso um oraculo para distinguir os
// dois casos.
var ErrInvalid = errors.New("codigo de voucher invalido ou ja utilizado")

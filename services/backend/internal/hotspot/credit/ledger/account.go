// Package ledger guarda o saldo, a politica e o historico do credito de cada dispositivo.
package ledger

import (
	"context"
	"database/sql"
	"time"

	"bindnet/backend/internal/hotspot/store/credittrace"
)

// Account representa o saldo/config de recarga de um
// dispositivo marcado como "precisa de credito para trafegar".
// blockedByCredit fica separado de hotspot_blocked_devices (bloqueio
// manual do admin) de proposito - os dois mecanismos nao devem se
// confundir nem se sobrescrever. Configured=true quando o admin
// configurou credito manualmente para esse MAC (via PATCH .../credit)
// ou o dispositivo ja resgatou algum voucher - nesses casos o
// override vence sobre o perfil vinculado (ver
// credit.SyncFromProfile em credit/sync.go).
type Account struct {
	MACAddress          string
	Enabled             bool
	BalanceBytes        int64
	RechargeAmountBytes *int64
	RechargePeriod      *string
	PlafondBytes        *int64
	NextRechargeAt      *time.Time
	BlockedByCredit     bool
	Configured          bool
}

func EnsureAccount(db *sql.DB, mac string) (Account, error) {
	var c Account
	err := db.QueryRow(`
		INSERT INTO hotspot_device_credit (mac_address)
		VALUES ($1)
		ON CONFLICT (mac_address) DO UPDATE SET mac_address = EXCLUDED.mac_address
		RETURNING mac_address, enabled, balance_bytes, recharge_amount_bytes, recharge_period,
		          plafond_bytes, next_recharge_at, blocked_by_credit, configured
	`, mac).Scan(&c.MACAddress, &c.Enabled, &c.BalanceBytes, &c.RechargeAmountBytes, &c.RechargePeriod,
		&c.PlafondBytes, &c.NextRechargeAt, &c.BlockedByCredit, &c.Configured)
	return c, err
}

// Debit desconta o total trafegado (download+upload) de um
// ciclo de reconciliacao do saldo de credito - chamado pelo loop em
// reconcile/loop.go, so quando o dispositivo tem credito habilitado.
// O trace do debito vai para o Mongo (creditTrace, alto volume, com
// TTL - ver store/credittrace/trace.go) em vez do Postgres.
func Debit(ctx context.Context, db *sql.DB, creditTrace *credittrace.Client, mac string, totalBytes int64) (newBalance int64, err error) {
	err = db.QueryRow(`
		UPDATE hotspot_device_credit
		SET balance_bytes = balance_bytes - $2, updated_at = CURRENT_TIMESTAMP
		WHERE mac_address = $1
		RETURNING balance_bytes
	`, mac, totalBytes).Scan(&newBalance)
	if err != nil {
		return 0, err
	}
	if err := creditTrace.RecordDebit(ctx, mac, -totalBytes, newBalance); err != nil {
		return 0, err
	}
	return newBalance, nil
}

func BlockedSet(db *sql.DB) (map[string]bool, error) {
	rows, err := db.Query(`SELECT mac_address FROM hotspot_device_credit WHERE blocked_by_credit`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	blocked := map[string]bool{}
	for rows.Next() {
		var mac string
		if err := rows.Scan(&mac); err != nil {
			return nil, err
		}
		blocked[mac] = true
	}
	return blocked, rows.Err()
}

func Unblock(db *sql.DB, mac string) error {
	_, err := db.Exec(`UPDATE hotspot_device_credit SET blocked_by_credit = false, updated_at = CURRENT_TIMESTAMP WHERE mac_address = $1`, mac)
	return err
}

func Block(db *sql.DB, mac string) error {
	_, err := db.Exec(`UPDATE hotspot_device_credit SET blocked_by_credit = true, updated_at = CURRENT_TIMESTAMP WHERE mac_address = $1`, mac)
	return err
}

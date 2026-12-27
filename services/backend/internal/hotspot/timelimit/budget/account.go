// Package budget guarda o saldo, a politica e as recargas de tempo de cada dispositivo.
package budget

import (
	"database/sql"
	"time"
)

func BlockedSet(db *sql.DB) (map[string]bool, error) {
	rows, err := db.Query(`SELECT mac_address FROM hotspot_device_time WHERE blocked_by_time`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var mac string
		if err := rows.Scan(&mac); err != nil {
			return nil, err
		}
		out[mac] = true
	}
	return out, rows.Err()
}

// Account representa o saldo/estado da limitacao por tempo de
// um dispositivo (limitstore.LimitType "time"). Espelha ledger.Account:
// blockedByTime fica separado do bloqueio manual, e Configured=true faz
// o device parar de herdar a politica de tempo do perfil vinculado (ver
// timelimit.SyncFromProfile). Modo budget usa balanceSeconds/recarga
// (gasto enquanto associado); modo deadline usa deadlineAt.
type Account struct {
	MACAddress      string
	Enabled         bool
	Mode            string
	BalanceSeconds  int64
	RechargeSeconds *int64
	RechargePeriod  *string
	PlafondSeconds  *int64
	NextRechargeAt  *time.Time
	DeadlineAt      *time.Time
	LastChargedAt   *time.Time
	BlockedByTime   bool
	Configured      bool
}

const AccountColumns = `mac_address, enabled, mode, balance_seconds, recharge_seconds, recharge_period,
	plafond_seconds, next_recharge_at, deadline_at, last_charged_at, blocked_by_time, configured`

func ScanAccount(row interface{ Scan(...any) error }) (Account, error) {
	var t Account
	err := row.Scan(&t.MACAddress, &t.Enabled, &t.Mode, &t.BalanceSeconds, &t.RechargeSeconds, &t.RechargePeriod,
		&t.PlafondSeconds, &t.NextRechargeAt, &t.DeadlineAt, &t.LastChargedAt, &t.BlockedByTime, &t.Configured)
	return t, err
}

func EnsureAccount(db *sql.DB, mac string) (Account, error) {
	return ScanAccount(db.QueryRow(`
		INSERT INTO hotspot_device_time (mac_address)
		VALUES ($1)
		ON CONFLICT (mac_address) DO UPDATE SET mac_address = EXCLUDED.mac_address
		RETURNING `+AccountColumns, mac))
}

package quotastore

import (
	"database/sql"
)

// BlockedSet devolve o conjunto de MACs com pelo menos um
// periodo de cota (diario/semanal/mensal) bloqueado agora - equivalente
// de ledger.BlockedSet (credit/ledger/account.go) para a fonte de
// bloqueio "quota esgotada" (ver SetDeviceQuotaPeriodBlocked em
// store/quotastore/periods.go).
func BlockedSet(db *sql.DB) (map[string]bool, error) {
	rows, err := db.Query(`SELECT DISTINCT mac_address FROM hotspot_device_quota_periods WHERE blocked`)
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

package budget

import (
	"database/sql"
)

// maxTimeDebitSeconds limita quanto de saldo um unico ciclo debita:
// timelimit.ReconcileDevice roda a ~1s por cliente ao vivo, entao o delta
// normal e ~1s. O teto evita drenar o saldo em bloco se o painel ficou
// fora do ar por muito tempo com o device ainda associado - nao se deve
// punir o usuario pelo downtime do backend (o last_charged_at nao anda
// enquanto o painel esta fora).
const maxTimeDebitSeconds = 30

// Debit desconta do saldo os segundos decorridos desde o
// ultimo debito (relogio do banco, via COALESCE para o primeiro tick sem
// last_charged_at), com teto maxTimeDebitSeconds, e reancorra
// last_charged_at. Devolve o saldo resultante.
func Debit(db *sql.DB, mac string) (int64, error) {
	var balance int64
	err := db.QueryRow(`
		UPDATE hotspot_device_time
		SET balance_seconds = balance_seconds - LEAST($2::bigint,
		        GREATEST(0, EXTRACT(EPOCH FROM (CURRENT_TIMESTAMP - COALESCE(last_charged_at, CURRENT_TIMESTAMP)))::bigint)),
		    last_charged_at = CURRENT_TIMESTAMP,
		    updated_at = CURRENT_TIMESTAMP
		WHERE mac_address = $1
		RETURNING balance_seconds
	`, mac, maxTimeDebitSeconds).Scan(&balance)
	return balance, err
}

func TouchCharged(db *sql.DB, mac string) error {
	_, err := db.Exec(`UPDATE hotspot_device_time SET last_charged_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE mac_address = $1`, mac)
	return err
}

func SetBlockedFlag(db *sql.DB, mac string, blocked bool) error {
	_, err := db.Exec(`UPDATE hotspot_device_time SET blocked_by_time = $2, updated_at = CURRENT_TIMESTAMP WHERE mac_address = $1`, mac, blocked)
	return err
}

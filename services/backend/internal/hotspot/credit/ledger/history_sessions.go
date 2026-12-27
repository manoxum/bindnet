package ledger

import (
	"database/sql"
	"time"
)

// listSessionMovements devolve toda sessao do MAC (aberta ou
// encerrada, com ou sem consumo ainda) como uma linha de debito da
// conta corrente de credito - entryType distingue "session_active" de
// "session_closed" para a UI diferenciar/filtrar. A data usada e
// updated_at (ultimo debito daquela sessao, ou o proprio started_at se
// nunca debitou nada), o jeito mais fiel de posicionar uma sessao
// ainda aberta na ordem cronologica do extrato. Sem saldo apos
// (BalanceAfterBytes fica nil): o saldo real muda a cada debito
// individual dentro da sessao, e esses ja nao moram mais no Postgres
// (ver store/credittrace/trace.go) - so o total consolidado.
func listSessionMovements(db *sql.DB, mac string, limit int) ([]Movement, error) {
	rows, err := db.Query(`
		SELECT id, started_at, ended_at, updated_at, total_bytes
		FROM hotspot_device_sessions
		WHERE mac_address = $1
		ORDER BY updated_at DESC
		LIMIT $2
	`, mac, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := []Movement{}
	for rows.Next() {
		var id, totalBytes int64
		var startedAt, updatedAt time.Time
		var endedAt sql.NullTime
		if err := rows.Scan(&id, &startedAt, &endedAt, &updatedAt, &totalBytes); err != nil {
			return nil, err
		}
		entryType := "session_active"
		startedAtStr := startedAt.Format(time.RFC3339)
		var endedAtStr *string
		if endedAt.Valid {
			entryType = "session_closed"
			formatted := endedAt.Time.Format(time.RFC3339)
			endedAtStr = &formatted
		}
		entries = append(entries, Movement{
			EntryType:   entryType,
			AmountBytes: -totalBytes,
			CreatedAt:   updatedAt.Format(time.RFC3339),
			SessionID:   &id,
			StartedAt:   &startedAtStr,
			EndedAt:     endedAtStr,
		})
	}
	return entries, rows.Err()
}

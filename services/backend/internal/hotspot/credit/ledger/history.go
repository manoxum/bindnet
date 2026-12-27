package ledger

import (
	"database/sql"
	"sort"
	"time"
)

const HistoryLimit = 100

type Movement struct {
	EntryType         string  `json:"entryType"`
	AmountBytes       int64   `json:"amountBytes"`
	BalanceAfterBytes *int64  `json:"balanceAfterBytes,omitempty"`
	CreatedAt         string  `json:"createdAt"`
	SessionID         *int64  `json:"sessionId,omitempty"`
	StartedAt         *string `json:"startedAt,omitempty"`
	EndedAt           *string `json:"endedAt,omitempty"`
}

// RecordHistory grava uma linha do extrato no Postgres - chamada
// logo apos cada UPDATE de balance_bytes por recarga manual, recarga
// automatica ou resgate de voucher (nunca por debito de trafego, ver
// credittrace.Client.RecordDebit e listSessionMovements).
func RecordHistory(db *sql.DB, mac, entryType string, amountBytes, balanceAfterBytes int64) error {
	_, err := db.Exec(`
		INSERT INTO hotspot_device_credit_history (mac_address, entry_type, amount_bytes, balance_after_bytes)
		VALUES ($1, $2, $3, $4)
	`, mac, entryType, amountBytes, balanceAfterBytes)
	return err
}

// ListHistory mescla recarga/resgate de voucher (Postgres) com
// sessoes, ativas ou encerradas, como debito (Postgres, ver
// listSessionMovements) numa unica conta corrente ordenada por data -
// nenhuma das duas fontes toca o Mongo aqui, so o clique num debito
// especifico (GET .../sessions/{id}/consumption) busca o trace bruto
// la.
func ListHistory(db *sql.DB, mac string, limit int) ([]Movement, error) {
	entries, err := listCreditRechargeHistory(db, mac, limit)
	if err != nil {
		return nil, err
	}
	debits, err := listSessionMovements(db, mac, limit)
	if err != nil {
		return nil, err
	}
	entries = append(entries, debits...)
	sort.Slice(entries, func(i, j int) bool { return entries[i].CreatedAt > entries[j].CreatedAt })
	if len(entries) > limit {
		entries = entries[:limit]
	}
	return entries, nil
}

func listCreditRechargeHistory(db *sql.DB, mac string, limit int) ([]Movement, error) {
	rows, err := db.Query(`
		SELECT entry_type, amount_bytes, balance_after_bytes, created_at
		FROM hotspot_device_credit_history
		WHERE mac_address = $1
		ORDER BY created_at DESC, id DESC
		LIMIT $2
	`, mac, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entries := []Movement{}
	for rows.Next() {
		var entryType string
		var amountBytes, balanceAfterBytes int64
		var createdAt time.Time
		if err := rows.Scan(&entryType, &amountBytes, &balanceAfterBytes, &createdAt); err != nil {
			return nil, err
		}
		entries = append(entries, Movement{
			EntryType:         entryType,
			AmountBytes:       amountBytes,
			BalanceAfterBytes: &balanceAfterBytes,
			CreatedAt:         createdAt.Format(time.RFC3339),
		})
	}
	return entries, rows.Err()
}

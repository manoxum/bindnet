// vouchers/batches.go gerencia a emissao em lote de vouchers -
// um lote agrupa todos os vouchers criados numa mesma chamada de
// emissao (vouchers/routes.go) para permitir listar e imprimir a
// emissao inteira de uma vez no painel.
package vouchers

import (
	"database/sql"
	"time"

	"bindnet/backend/internal/hotspot/store/voucherstore"
)

type hotspotVoucherBatch struct {
	ID            string    `json:"id"`
	AmountBytes   int64     `json:"amountBytes"`
	AmountUnit    string    `json:"amountUnit"`
	Quantity      int       `json:"quantity"`
	Note          string    `json:"note,omitempty"`
	CreatedAt     time.Time `json:"createdAt"`
	ActiveCount   int       `json:"activeCount"`
	RedeemedCount int       `json:"redeemedCount"`
	RevokedCount  int       `json:"revokedCount"`
}

func listVoucherBatches(db *sql.DB) ([]hotspotVoucherBatch, error) {
	rows, err := db.Query(`
		SELECT b.id, b.amount_bytes, b.amount_unit, b.quantity, COALESCE(b.note, ''), b.created_at,
		       COUNT(*) FILTER (WHERE v.status = 'active') AS active_count,
		       COUNT(*) FILTER (WHERE v.status = 'redeemed') AS redeemed_count,
		       COUNT(*) FILTER (WHERE v.status = 'revoked') AS revoked_count
		FROM hotspot_voucher_batches b
		LEFT JOIN hotspot_vouchers v ON v.batch_id = b.id
		GROUP BY b.id
		ORDER BY b.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	batches := []hotspotVoucherBatch{}
	for rows.Next() {
		var b hotspotVoucherBatch
		if err := rows.Scan(&b.ID, &b.AmountBytes, &b.AmountUnit, &b.Quantity, &b.Note, &b.CreatedAt,
			&b.ActiveCount, &b.RedeemedCount, &b.RevokedCount); err != nil {
			return nil, err
		}
		batches = append(batches, b)
	}
	return batches, rows.Err()
}

func getVoucherBatch(db *sql.DB, id string) (hotspotVoucherBatch, error) {
	var b hotspotVoucherBatch
	err := db.QueryRow(`
		SELECT b.id, b.amount_bytes, b.amount_unit, b.quantity, COALESCE(b.note, ''), b.created_at,
		       COUNT(*) FILTER (WHERE v.status = 'active') AS active_count,
		       COUNT(*) FILTER (WHERE v.status = 'redeemed') AS redeemed_count,
		       COUNT(*) FILTER (WHERE v.status = 'revoked') AS revoked_count
		FROM hotspot_voucher_batches b
		LEFT JOIN hotspot_vouchers v ON v.batch_id = b.id
		WHERE b.id = $1
		GROUP BY b.id
	`, id).Scan(&b.ID, &b.AmountBytes, &b.AmountUnit, &b.Quantity, &b.Note, &b.CreatedAt,
		&b.ActiveCount, &b.RedeemedCount, &b.RevokedCount)
	return b, err
}

// insertVoucherBatch cria o registro do lote e, em seguida, os
// vouchers vinculados a ele - agrupamento que permite listar e
// imprimir a emissao inteira de uma vez (ver HotspotVouchersCard e
// HotspotVoucherBatchDetail no frontend).
func insertVoucherBatch(db *sql.DB, quantity int, amountBytes int64, amountUnit, note string) (hotspotVoucherBatch, []voucherstore.Voucher, error) {
	batchID, err := voucherstore.GenerateBatchID()
	if err != nil {
		return hotspotVoucherBatch{}, nil, err
	}
	var batch hotspotVoucherBatch
	err = db.QueryRow(`
		INSERT INTO hotspot_voucher_batches (id, amount_bytes, amount_unit, quantity, note)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''))
		RETURNING id, amount_bytes, amount_unit, quantity, COALESCE(note, ''), created_at
	`, batchID, amountBytes, amountUnit, quantity, note).Scan(
		&batch.ID, &batch.AmountBytes, &batch.AmountUnit, &batch.Quantity, &batch.Note, &batch.CreatedAt)
	if err != nil {
		return hotspotVoucherBatch{}, nil, err
	}
	batch.ActiveCount = quantity

	vouchers := make([]voucherstore.Voucher, 0, quantity)
	for i := 0; i < quantity; i++ {
		voucher, err := voucherstore.InsertWithRetry(db, batchID, amountBytes, note)
		if err != nil {
			return hotspotVoucherBatch{}, nil, err
		}
		vouchers = append(vouchers, voucher)
	}
	return batch, vouchers, nil
}

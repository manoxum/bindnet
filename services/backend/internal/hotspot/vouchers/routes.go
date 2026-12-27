// Package vouchers emite, lista, revoga e resgata vouchers de credito.
//
// vouchers/routes.go gerencia vouchers (cartoes de recarga) do
// hotspot - emitidos em lote pelo admin com um valor fixo em bytes,
// resgatados uma unica vez pelo proprio dispositivo sem login (ver
// portal/routes.go), incrementando o saldo de credito exatamente como
// uma recarga manual (credit/recharge.go). A criacao/listagem
// dos lotes (hotspot_voucher_batches) fica em vouchers/batches.go.
package vouchers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/store/voucherstore"
)

func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, audit *audit.Client) {
	registerBatchRoutes(mux, admin, db, audit)

	mux.HandleFunc("GET /api/hotspot/vouchers", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		vouchers, err := listVouchers(db, r.URL.Query().Get("status"), r.URL.Query().Get("batchId"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(vouchers)
	}))

	mux.HandleFunc("DELETE /api/hotspot/vouchers/{code}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")
		revoked, err := revokeVoucher(db, code)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !revoked {
			http.Error(w, "voucher inexistente ou ja usado/revogado", http.StatusConflict)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "voucher_revoked", username, map[string]any{"code": code})
		w.WriteHeader(http.StatusNoContent)
	}))
}

func listVouchers(db *sql.DB, status, batchID string) ([]voucherstore.Voucher, error) {
	query := `
		SELECT code, COALESCE(batch_id, ''), amount_bytes, status, COALESCE(note, ''), COALESCE(redeemed_by_mac, ''), redeemed_at, created_at
		FROM hotspot_vouchers
	`
	conditions := []string{}
	args := []any{}
	if status != "" {
		args = append(args, status)
		conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)))
	}
	if batchID != "" {
		args = append(args, batchID)
		conditions = append(conditions, fmt.Sprintf("batch_id = $%d", len(args)))
	}
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += ` ORDER BY created_at DESC`

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	vouchers := []voucherstore.Voucher{}
	for rows.Next() {
		var v voucherstore.Voucher
		var redeemedAt sql.NullTime
		if err := rows.Scan(&v.Code, &v.BatchID, &v.AmountBytes, &v.Status, &v.Note, &v.RedeemedByMAC, &redeemedAt, &v.CreatedAt); err != nil {
			return nil, err
		}
		if redeemedAt.Valid {
			v.RedeemedAt = &redeemedAt.Time
		}
		vouchers = append(vouchers, v)
	}
	return vouchers, rows.Err()
}

func revokeVoucher(db *sql.DB, code string) (bool, error) {
	result, err := db.Exec(`UPDATE hotspot_vouchers SET status = 'revoked' WHERE code = $1 AND status = 'active'`, code)
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return rows > 0, nil
}

// Redeem e a operacao atomica de resgate: reivindica o codigo
// (so uma vez, garantido pelo "WHERE status='active'" + o lock de linha
// implicito do UPDATE) e credita o saldo do MAC chamador. O dispositivo
// que resgata um voucher passa a ter credito com saldo real rastreado -
// marca configured=true para que uma edicao futura do perfil vinculado
// nao apague esse saldo/config silenciosamente (ver
// credit.SyncFromProfile em credit/sync.go).

package vouchers

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/hotspot/store/voucherstore"
)

type hotspotVoucherIssueRequest struct {
	AmountBytes int64  `json:"amountBytes"`
	AmountUnit  string `json:"amountUnit"`
	Quantity    int    `json:"quantity"`
	Note        string `json:"note,omitempty"`
}

// voucherAmountUnits e o mesmo conjunto de limitstore.RateUnit usado no frontend
// (hotspot-limits-types.ts) - validado aqui so para nao gravar lixo na
// coluna com CHECK do Postgres (ver migration
// 20260707050000_hotspot_voucher_batch_amount_unit).
var voucherAmountUnits = map[string]bool{
	"kbit": true, "mbit": true, "gbit": true,
	"kbyte": true, "mbyte": true, "gbyte": true,
}

type hotspotVoucherIssueResponse struct {
	Batch    hotspotVoucherBatch    `json:"batch"`
	Vouchers []voucherstore.Voucher `json:"vouchers"`
}

func registerBatchRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, audit *audit.Client) {
	mux.HandleFunc("GET /api/hotspot/voucher-batches", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		batches, err := listVoucherBatches(db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(batches)
	}))

	mux.HandleFunc("GET /api/hotspot/voucher-batches/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		batch, err := getVoucherBatch(db, r.PathValue("id"))
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.Error(w, "lote nao encontrado", http.StatusNotFound)
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(batch)
	}))

	mux.HandleFunc("POST /api/hotspot/vouchers", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var req hotspotVoucherIssueRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.AmountBytes <= 0 {
			http.Error(w, "campo 'amountBytes' deve ser positivo", http.StatusBadRequest)
			return
		}
		if req.Quantity <= 0 {
			req.Quantity = 1
		}
		if req.Quantity > maxVoucherBatchSize {
			http.Error(w, fmt.Sprintf("no maximo %d vouchers por emissao", maxVoucherBatchSize), http.StatusBadRequest)
			return
		}
		if req.AmountUnit == "" {
			req.AmountUnit = "gbyte"
		}
		if !voucherAmountUnits[req.AmountUnit] {
			http.Error(w, "campo 'amountUnit' invalido", http.StatusBadRequest)
			return
		}
		note := strings.TrimSpace(req.Note)
		batch, vouchers, err := insertVoucherBatch(db, req.Quantity, req.AmountBytes, req.AmountUnit, note)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		username, _ := auth.SessionUser(r, admin)
		audit.Record(r.Context(), "voucher_issued", username, map[string]any{
			"batchId": batch.ID, "quantity": req.Quantity, "amountBytes": req.AmountBytes,
		})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(hotspotVoucherIssueResponse{Batch: batch, Vouchers: vouchers})
	}))
}

const maxVoucherBatchSize = 100

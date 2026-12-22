// hotspot_credit_trace.go grava e le o trace bruto de debito de credito
// (uma linha por ciclo de reconciliacao que desconta trafego do saldo)
// na colecao CloverDB hotspot_credit_debits - alto volume (uma linha a
// cada ciclo do loop em hotspot_reconcile.go por dispositivo com
// credito habilitado), por isso mora na CloverDB com limpeza por
// retencao em vez do Postgres. Recarga manual/automatica e resgate de
// voucher continuam no Postgres (hotspot_credit_history.go) - sao eventos
// raros, ligados a acao humana ou dinheiro, sem motivo pra expirar sozinhos.
package store

import (
	"bindnet/backend/internal/platform/config"
	"context"
	"log"
	"strconv"
	"time"

	"github.com/ostafen/clover"
)

const creditTraceCollection = "hotspot_credit_debits"

type CreditTraceClient struct {
	db *clover.DB
}

type creditDebitResponse struct {
	AmountBytes       int64  `json:"amountBytes"`
	BalanceAfterBytes int64  `json:"balanceAfterBytes"`
	CreatedAt         string `json:"createdAt"`
}

// OpenCreditTrace usa a CloverDB ja aberta para auditoria (ver audit.go)
// numa colecao separada - credito nao e trilha de auditoria do painel, e
// dado de negocio. Alem de preparar a colecao, apaga o que passou da
// retencao e repete a limpeza periodicamente (a CloverDB nao tem TTL).
func OpenCreditTrace(ctx context.Context, db *clover.DB) (*CreditTraceClient, error) {
	exists, err := db.HasCollection(creditTraceCollection)
	if err != nil {
		return nil, err
	}
	if !exists {
		if err := db.CreateCollection(creditTraceCollection); err != nil {
			return nil, err
		}
	}
	trace := &CreditTraceClient{db: db}
	trace.purgeExpired()
	go trace.purgeLoop(ctx)
	return trace, nil
}

func creditTraceRetention() time.Duration {
	days, err := strconv.Atoi(config.Getenv("HOTSPOT_CREDIT_TRACE_RETENTION_DAYS", "180"))
	if err != nil || days <= 0 {
		days = 180
	}
	return time.Duration(days) * 24 * time.Hour
}

func (c *CreditTraceClient) purgeLoop(ctx context.Context) {
	ticker := time.NewTicker(6 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.purgeExpired()
		}
	}
}

// purgeExpired apaga os debitos mais antigos que a retencao configurada
// (HOTSPOT_CREDIT_TRACE_RETENTION_DAYS), ja que a CloverDB nao expira sozinha.
func (c *CreditTraceClient) purgeExpired() {
	limit := time.Now().Add(-creditTraceRetention()).UnixMilli()
	if err := c.db.Query(creditTraceCollection).Where(clover.Field("createdAt").Lt(limit)).Delete(); err != nil {
		log.Printf("[backend] erro ao limpar trace de credito expirado: %v", err)
	}
}

// RecordDebit grava uma linha do trace de debito - chamada logo apos
// cada UPDATE de balance_bytes por consumo de trafego (ver
// debitDeviceCredit em hotspot_credit.go).
func (c *CreditTraceClient) RecordDebit(ctx context.Context, mac string, amountBytes, balanceAfterBytes int64) error {
	doc := clover.NewDocument()
	doc.Set("mac", mac)
	doc.Set("amountBytes", amountBytes)
	doc.Set("balanceAfterBytes", balanceAfterBytes)
	doc.Set("createdAt", time.Now().UnixMilli())
	_, err := c.db.InsertOne(creditTraceCollection, doc)
	return err
}

// ListDebits devolve o trace de debito de um MAC, mais recente
// primeiro. since/until (opcionais) filtram por janela de tempo -
// usado pelo detalhe de consumo de uma sessao especifica
// (GET .../sessions/{id}/consumption); limit <= 0 nao limita - usado
// pelo extrato de credito completo (GET .../credit/history).
func (c *CreditTraceClient) ListDebits(ctx context.Context, mac string, since, until *time.Time, limit int64) ([]creditDebitResponse, error) {
	criteria := clover.Field("mac").Eq(mac)
	if since != nil {
		criteria = criteria.And(clover.Field("createdAt").GtEq(since.UnixMilli()))
	}
	if until != nil {
		criteria = criteria.And(clover.Field("createdAt").LtEq(until.UnixMilli()))
	}
	query := c.db.Query(creditTraceCollection).Where(criteria).Sort(clover.SortOption{Field: "createdAt", Direction: -1})
	if limit > 0 {
		query = query.Limit(int(limit))
	}
	docs, err := query.FindAll()
	if err != nil {
		return nil, err
	}
	entries := make([]creditDebitResponse, 0, len(docs))
	for _, doc := range docs {
		entries = append(entries, creditDebitResponse{
			AmountBytes:       asInt64(doc.Get("amountBytes")),
			BalanceAfterBytes: asInt64(doc.Get("balanceAfterBytes")),
			CreatedAt:         time.UnixMilli(asInt64(doc.Get("createdAt"))).Format(time.RFC3339),
		})
	}
	return entries, nil
}

// asInt64 normaliza o numero lido da CloverDB (int64 ou float64, conforme
// o caminho de leitura) para int64.
func asInt64(value any) int64 {
	switch v := value.(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case float64:
		return int64(v)
	}
	return 0
}

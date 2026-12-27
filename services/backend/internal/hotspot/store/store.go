// Package store e a fachada dos dados do hotspot para os pacotes de fora
// (cmd/backend, internal/dns, internal/setup). Dentro do hotspot importam-se
// diretamente os subpacotes, um por conjunto de tabelas.
package store

import (
	"context"
	"database/sql"

	"github.com/ostafen/clover"

	"bindnet/backend/internal/hotspot/store/credittrace"
	"bindnet/backend/internal/hotspot/store/settings"
)

// CreditTraceClient regista os debitos de credito na CloverDB.
type CreditTraceClient = credittrace.Client

// OpenCreditTrace abre o registo de debitos sobre a CloverDB da auditoria.
func OpenCreditTrace(ctx context.Context, db *clover.DB) (*CreditTraceClient, error) {
	return credittrace.Open(ctx, db)
}

// GetHotspotConfig le a configuracao do hotspot, com os valores padrao.
func GetHotspotConfig(ctx context.Context, db *sql.DB) (map[string]string, error) {
	return settings.Get(ctx, db)
}

// MissingHotspotRuntimeKey devolve a primeira chave obrigatoria em falta.
func MissingHotspotRuntimeKey(config map[string]string) string {
	return settings.MissingRuntimeKey(config)
}

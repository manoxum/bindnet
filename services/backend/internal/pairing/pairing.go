// Package pairing implementa o emparelhamento entre Bindnets: um no emite o
// pedido, o outro aceita ou recusa, e so emparelhamentos ativos trocam
// rotas, tuneis e acessos aos servicos expostos. Cada lado decide o que
// oferece ao outro (e por quanto tempo) e qualquer lado revoga quando quiser.
//
// Os dois nos trocam chaves X25519 no pedido e na aceitacao; da chave
// partilhada saem a assinatura HMAC dos pedidos entre os nos (descoberta,
// estado, revogacao) e o token que o tunel envia ao nginx do outro no.
package pairing

import (
	"database/sql"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/pairing/engine"
	"bindnet/backend/internal/pairing/panel"
)

// Service gere os emparelhamentos deste no.
type Service struct{ e *engine.Engine }

// NewService monta o servico; onChange e chamado quando um emparelhamento
// muda de forma que afeta tuneis e acessos (ex.: reconciliar os tuneis).
func NewService(db *sql.DB, caPEM string, onChange func()) *Service {
	return &Service{e: engine.New(db, caPEM, onChange)}
}

// RegisterRoutes regista a API do painel (com sessao) e a API entre nos.
func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, s *Service, aud *audit.Client) {
	e := s.e
	if e == nil {
		// Um Service vazio tambem regista as rotas (usado nos testes de conflito).
		e = new(engine.Engine)
	}
	panel.RegisterRoutes(mux, admin, e, aud)
}

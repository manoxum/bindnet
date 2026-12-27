package engine

import (
	"database/sql"
	"net/http"

	"bindnet/backend/internal/pairing/access"
	"bindnet/backend/internal/pairing/actions"
	"bindnet/backend/internal/pairing/inbound"
	"bindnet/backend/internal/pairing/meshssh"
	"bindnet/backend/internal/pairing/mobile"
	"bindnet/backend/internal/pairing/node"
	"bindnet/backend/internal/pairing/reconcile"
)

// Engine liga os subdominios do emparelhamento sobre o mesmo no.
type Engine struct {
	Node       *node.Node
	Actions    *actions.Actions
	Reconciler *reconcile.Reconciler
	Phones     *mobile.Phones
	Gate       *access.Gate
	Inbound    *inbound.Inbound
	SSH        *meshssh.SSH
}

// New monta o emparelhamento deste no (ver node.New).
func New(db *sql.DB, caPEM string, onChange func()) *Engine {
	n := node.New(db, caPEM, onChange)
	reconciler := &reconcile.Reconciler{Node: n}
	return &Engine{Node: n, Actions: &actions.Actions{Node: n}, Reconciler: reconciler, Phones: &mobile.Phones{Node: n},
		Gate: &access.Gate{Node: n}, Inbound: &inbound.Inbound{Node: n, Sync: reconciler}, SSH: &meshssh.SSH{Node: n}}
}

// RegisterPeerRoutes regista a API publica entre nos.
func (e *Engine) RegisterPeerRoutes(mux *http.ServeMux) {
	inbound.RegisterPeerRoutes(mux, e.Inbound, e.Phones, e.Gate)
}

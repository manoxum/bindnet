package node

import (
	"context"
	"database/sql"
	"sync"
	"time"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/netaddr"
	"bindnet/backend/internal/pairing/store"
)

// Node e o estado partilhado pelos subdominios do emparelhamento: base de
// dados, identidade, caches e ligacoes feitas no arranque.
type Node struct {
	DB        *sql.DB
	CAPEM     string
	PanelPort string
	OnChange  func()
	// Mu serializa as mudancas de estado dos emparelhamentos.
	Mu       sync.Mutex
	Auth     AuthCache
	Modes    ModeCache
	Reach    Reach
	notifier Notifier
	catalog  model.Catalog
}

// New monta o no; onChange e chamado quando um emparelhamento muda de forma
// que afeta tuneis e acessos (ex.: reconciliar os tuneis).
func New(db *sql.DB, caPEM string, onChange func()) *Node {
	return &Node{DB: db, CAPEM: caPEM, PanelPort: netaddr.DirectPort, OnChange: onChange, Auth: NewAuthCache()}
}

func (s *Node) Changed() {
	s.Auth.Clear()
	if s.OnChange != nil {
		go s.OnChange()
	}
}

// List devolve os emparelhamentos com o estado real.
func (s *Node) List(ctx context.Context) ([]model.Public, error) {
	pairings, err := store.List(ctx, s.DB)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	views := make([]model.Public, len(pairings))
	for i, p := range pairings {
		views[i] = p.Public(now)
	}
	return views, nil
}

// Live devolve os emparelhamentos ativos e dentro da validade.
func (s *Node) Live(ctx context.Context) ([]model.Pairing, error) {
	pairings, err := store.List(ctx, s.DB)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	var live []model.Pairing
	for _, p := range pairings {
		if p.Live(now) {
			live = append(live, p)
		}
	}
	return live, nil
}

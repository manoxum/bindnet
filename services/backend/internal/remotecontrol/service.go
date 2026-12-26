package remotecontrol

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"bindnet/backend/internal/pairing"
)

// Peers e o que se usa dos emparelhamentos.
type Peers interface {
	List(ctx context.Context) ([]pairing.Public, error)
	CallPeer(ctx context.Context, p pairing.Pairing, method, suffix string, body, out any) error
	Notify(title, message string, external bool)
}

// Service junta os acordos de controle aos emparelhamentos.
type Service struct {
	db    *sql.DB
	peers Peers

	// saving protege ler-decidir-gravar; nunca se fala com o outro no com ele.
	saving sync.Mutex

	mu      sync.Mutex
	changed chan struct{} // fecha-se a cada mudanca
	views   map[string]int
	status  json.RawMessage
	seenAt  time.Time
}

func NewService(db *sql.DB, peers Peers) *Service {
	return &Service{db: db, peers: peers, changed: make(chan struct{}), views: map[string]int{}}
}

type entry struct {
	pairing pairing.Pairing
	grant   Grant
}

func (s *Service) load(ctx context.Context) ([]entry, error) {
	pairings, err := s.peers.List(ctx)
	if err != nil {
		return nil, err
	}
	grants, err := loadAll(ctx, s.db)
	if err != nil {
		return nil, err
	}
	entries := make([]entry, 0, len(pairings))
	for _, view := range pairings {
		grant, found := grants[view.ID]
		if !found {
			grant = newGrant()
		}
		entries = append(entries, entry{view.Pairing, grant})
	}
	return entries, nil
}

func (s *Service) find(ctx context.Context, id string) (entry, error) {
	entries, err := s.load(ctx)
	if err != nil {
		return entry{}, err
	}
	for _, e := range entries {
		if e.pairing.ID == id {
			return e, nil
		}
	}
	return entry{}, pairing.ErrNotFound
}

// errChanged: o acordo mudou enquanto se falava com o outro no.
var errChanged = errors.New("o emparelhamento de controle mudou entretanto; tente de novo")

// update rele o acordo, aplica change e grava. change devolve um erro para
// desistir.
func (s *Service) update(ctx context.Context, id string, change func(p pairing.Pairing, g *Grant) error) (Node, error) {
	s.saving.Lock()
	defer s.saving.Unlock()
	e, err := s.find(ctx, id)
	if err != nil {
		return Node{}, err
	}
	if err := change(e.pairing, &e.grant); err != nil {
		return Node{}, err
	}
	if err := save(ctx, s.db, id, e.grant); err != nil {
		return Node{}, err
	}
	s.wake()
	return newNode(e.pairing, e.grant, time.Now()), nil
}

// Nodes lista os nos com emparelhamento ativo.
func (s *Service) Nodes(ctx context.Context) ([]Node, error) {
	entries, err := s.load(ctx)
	nodes := []Node{}
	if err != nil {
		return nodes, err
	}
	secrets, err := passwords(ctx, s.db)
	for now, i := time.Now(), 0; i < len(entries); i++ {
		if entries[i].pairing.Live(now) {
			node := newNode(entries[i].pairing, entries[i].grant, now)
			node.PasswordScreen, node.Password = secrets[node.ID]
			nodes = append(nodes, node)
		}
	}
	return nodes, err
}

// SetLayout liga, desliga e posiciona: decide so quem controla.
func (s *Service) SetLayout(ctx context.Context, id string, layout Layout) (Node, error) {
	if err := layout.validate(); err != nil {
		return Node{}, err
	}
	return s.update(ctx, id, func(p pairing.Pairing, g *Grant) error {
		if layout.Enabled && (newNode(p, *g, time.Now()).State != StateActive || g.Mode == ModeReceive) {
			return errors.New("não há emparelhamento de controle válido para controlar este nó")
		}
		g.Layout = layout
		return nil
	})
}

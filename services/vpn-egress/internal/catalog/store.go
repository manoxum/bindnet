// Package catalog owns the safe management view and refresh of VPN candidates.
package catalog

import (
	"bindnet/vpn-egress/internal/providers"
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"path/filepath"
	"sync"
	"time"
)

type Store struct {
	mu       sync.Mutex
	root     string
	discover func(context.Context, string) ([]vpngate.Server, error)
	refresh  chan struct{}
	// descoberta em segundo plano (ver job.go)
	discoverProgress func(context.Context, string, providers.Progress) ([]vpngate.Server, error)
	jobs             jobState
	// afterDiscovery corre depois de uma descoberta pedida pelo operador (ver gateway/tester.go).
	afterDiscovery func()
}

// OnDiscovered regista o gancho que corre depois de cada descoberta em segundo plano concluida.
func (s *Store) OnDiscovered(hook func()) { s.afterDiscovery = hook }

func New(root string) *Store {
	return &Store{root: root, discover: providers.DiscoverEnabled, refresh: make(chan struct{}, 1), discoverProgress: defaultProgress}
}

func (s *Store) Providers() ([]providers.Metadata, error) { return providers.List(s.root) }
func (s *Store) SetProvider(id string, enabled bool) (providers.Metadata, error) {
	return providers.SetEnabled(s.root, id, enabled)
}

func (s *Store) Refresh(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 35*time.Second)
	defer cancel()
	select {
	case s.refresh <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-s.refresh }()
	servers, err := s.discover(ctx, s.root)
	if err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return s.merge(servers)
}

// merge guarda os servidores descobertos no catalogo, conservando IDs e historico.
func (s *Store) merge(servers []vpngate.Server) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var err error
	if err = vpngate.RefreshAccounts(filepath.Join(s.root, "profiles"), servers); err != nil {
		return err
	}
	local, err := vpngate.ReadLocal(filepath.Join(s.root, "profiles"))
	if err != nil {
		return err
	}
	pool := vpngate.Load(filepath.Join(s.root, "pool.json"))
	pool.MergeSources(servers, local, time.Now())
	return pool.Save(filepath.Join(s.root, "pool.json"))
}

// Retry removes a cooldown only. It does not claim the candidate was verified.
func (s *Store) Retry(id string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pool := vpngate.Load(filepath.Join(s.root, "pool.json"))
	for index := range pool.Records {
		r := &pool.Records[index]
		if r.Server.ID != id {
			continue
		}
		r.RetryAt, r.Healthy = time.Time{}, false
		return true, pool.Save(filepath.Join(s.root, "pool.json"))
	}
	return false, nil
}

func (s *Store) ServerExists(id string, status map[string]any) bool {
	for _, row := range s.Servers(status) {
		if row.ID == id && row.Enabled {
			return true
		}
	}
	return false
}

// RecordTest grava o resultado de um teste pelo ID do servidor (os indices mudam
// em cada fusao do catalogo). Devolve false se o servidor ja nao existe.
func (s *Store) RecordTest(id string, healthy bool, reason string, now time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	path := filepath.Join(s.root, "pool.json")
	pool := vpngate.Load(path)
	for index := range pool.Records {
		if pool.Records[index].Server.ID == id {
			pool.Result(index, healthy, reason, now)
			return true, pool.Save(path)
		}
	}
	return false, nil
}

// Pending lista os IDs de servidores ativos, garantindo espaço por provedor, que nunca
// foram testados ou cujo teste e anterior a fresh (no maximo limit).
func (s *Store) Pending(limit int, fresh time.Duration, now time.Time) []string {
	if limit <= 0 {
		return nil
	}
	pending := []Server{}
	for _, row := range s.Servers(nil) {
		if row.Enabled && (row.CheckedAt.IsZero() || now.Sub(row.CheckedAt) > fresh) {
			pending = append(pending, row)
		}
	}
	ids, selected, providers := []string{}, map[string]bool{}, map[string]bool{}
	// Reserva um teste por provedor antes de completar o lote pela classificação.
	// Catálogos grandes não podem impedir que uma fonte nova seja testada.
	for _, row := range pending {
		if !providers[row.Provider] {
			ids = append(ids, row.ID)
			selected[row.ID] = true
			providers[row.Provider] = true
		}
		if len(ids) >= limit {
			return ids
		}
	}
	for _, row := range pending {
		if !selected[row.ID] {
			ids = append(ids, row.ID)
		}
		if len(ids) >= limit {
			break
		}
	}
	return ids
}

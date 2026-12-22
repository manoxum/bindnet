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
}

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

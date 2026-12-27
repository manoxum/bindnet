package exposure

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"time"

	"bindnet/backend/internal/exposure/registry"
	"bindnet/backend/internal/exposure/sites"
)

// RefreshSites volta a gerar o site de cada exposicao e grava os que
// mudaram (ex.: quando o formato do site muda numa atualizacao, como a
// autorizacao por emparelhamento). Se o nginx recusar, repoe os antigos.
func (s *Service) RefreshSites(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	items, err := registry.List(ctx, s.db)
	if err != nil {
		return err
	}
	previous := map[string]string{}
	for _, item := range items {
		_, originTLS, err := sites.Info(s.root, item.Service, item.Wildcard)
		if err != nil {
			continue
		}
		path := filepath.Join(s.root, "sites-available", sites.FileName(item.FQDN))
		old, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		site := sites.Render(item.FQDN, item.Service, originTLS, item.Wildcard)
		if string(old) == site {
			continue
		}
		if err := sites.Write(s.root, item.FQDN, site); err != nil {
			return err
		}
		previous[item.FQDN] = string(old)
	}
	if len(previous) == 0 {
		return nil
	}
	config, _, err := s.config(ctx)
	if err == nil {
		err = s.activate(ctx, config)
	}
	if err != nil {
		for fqdn, old := range previous {
			_ = sites.Write(s.root, fqdn, old)
		}
		return err
	}
	log.Printf("[backend] exposicoes: %d site(s) atualizado(s)", len(previous))
	return nil
}

// StartRefreshLoop atualiza os sites das exposicoes no arranque e depois
// periodicamente.
func (s *Service) StartRefreshLoop(ctx context.Context, interval time.Duration) {
	for {
		if err := s.RefreshSites(ctx); err != nil {
			log.Printf("[backend] exposicoes: falha ao atualizar os sites: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
		}
	}
}

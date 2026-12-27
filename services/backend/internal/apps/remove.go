package apps

import (
	"context"
	"errors"
	"log"
	"strings"

	"bindnet/backend/internal/apps/catalog"
	"bindnet/backend/internal/nginxsites"
)

// Remove desfaz a integracao: desativa e apaga o site, reativa os sites
// que ele substituiu e revoga o token.
func (s *Service) Remove(ctx context.Context, appID string) error {
	if _, ok := catalog.Find(appID); !ok {
		return ErrNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	records, err := s.records(ctx)
	if err != nil {
		return err
	}
	r, ok := records[appID]
	if !ok {
		return ErrNotFound
	}
	content, err := s.sites.Read(r.Domain)
	ours := err == nil && strings.HasPrefix(content, nginxsites.AppMarkerPrefix+" "+appID)
	if ours {
		if err := s.sites.SetEnabled(ctx, r.Domain, false); err != nil && !errors.Is(err, nginxsites.ErrNotFound) {
			return err
		}
		if err := s.sites.Delete(ctx, r.Domain); err != nil && !errors.Is(err, nginxsites.ErrNotFound) {
			return err
		}
	}
	// Um site editado a mao continua a servir o dominio: reativar o antigo
	// poria dois sites com o mesmo nome.
	if ours || errors.Is(err, nginxsites.ErrNotFound) {
		if err := s.restoreSites(ctx, r.ReplacedSites); err != nil {
			return err
		}
	} else if len(r.ReplacedSites) > 0 {
		log.Printf("[backend] site %s foi editado; os sites substituídos (%s) ficam desativados", r.Domain, joinNames(r.ReplacedSites))
	}
	if r.TokenID != "" {
		if err := s.revoke(ctx, r.TokenID); err != nil {
			return err
		}
	}
	_, err = s.db.ExecContext(ctx, `DELETE FROM app_integrations WHERE app_id=$1`, appID)
	return err
}

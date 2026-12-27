package meshtunnel

import (
	"context"
	"fmt"

	"bindnet/backend/internal/meshtunnel/entrances"
	"bindnet/backend/internal/meshtunnel/sites"
	"bindnet/backend/internal/pairing"
	"bindnet/backend/internal/platform/config"
)

// syncDirect garante o site do canal direto; changed pede reload do nginx.
func (s *Service) syncDirect(ctx context.Context) (changed bool, err error) {
	names, plain, err := s.phoneNames(ctx)
	if err != nil {
		return false, err
	}
	site := entrances.RenderDirect(names, plain, config.Getenv("BACKEND_PORT", "8090"))
	if sites.Content(s.root, entrances.DirectSiteName) == site {
		return false, nil
	}
	if err := s.ensureCert(entrances.DirectCertificateName, []string{pairing.DirectDomain}); err != nil {
		return false, fmt.Errorf("falha ao emitir o certificado do canal direto: %w", err)
	}
	return true, sites.Write(s.root, entrances.DirectSiteName, site)
}

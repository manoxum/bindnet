package publishing

import (
	"context"
	"log"
	"time"

	"bindnet/backend/internal/integrationsites/registry"
	"bindnet/backend/internal/integrationsites/sitespec"
)

// RenewLoop renova os certificados a menos de 30 dias do fim e recarrega
// o nginx quando algum mudou.
func (s *Service) RenewLoop(ctx context.Context, tick time.Duration) {
	ticker := time.NewTicker(tick)
	defer ticker.Stop()
	for {
		s.renewAll(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Service) renewAll(ctx context.Context) {
	sites, err := registry.List(ctx, s.DB, "")
	if err != nil {
		return
	}
	changed := false
	seen := map[string]bool{}
	for _, site := range sites {
		if site.SSL != "bindnet" || seen[site.CertName] {
			continue
		}
		seen[site.CertName] = true
		certName, certDomains := sitespec.CertificateFor(site.Spec, site.Name)
		_, _, renewed, err := s.certs.Ensure(ctx, certName, certDomains)
		if err != nil {
			log.Printf("[backend] renovação do certificado de %s falhou: %v", site.Name, err)
			continue
		}
		if renewed {
			log.Printf("[backend] certificado de %s renovado", site.Name)
			changed = true
		}
	}
	if changed {
		if err := s.Edge.Reload(ctx); err != nil {
			log.Printf("[backend] nginx não recarregou após renovar certificados: %v", err)
		}
	}
}

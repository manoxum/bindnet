package integrationsites

import (
	"context"
	"log"
	"time"
)

// releaseCertificate remove um certificado que nenhum site usa ja (os
// curingas sao partilhados pelos sites da mesma stack).
func (s *Service) releaseCertificate(ctx context.Context, certName string) {
	var users int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM integration_sites WHERE cert_name = $1`, certName).Scan(&users); err != nil || users > 0 {
		return
	}
	if err := s.certs.Remove(ctx, certName); err != nil {
		log.Printf("[backend] falha ao remover o certificado %s: %v", certName, err)
	}
}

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
	sites, err := listSites(ctx, s.db, "")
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
		certName, certDomains := CertificateFor(site.Spec, site.Name)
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
		if err := s.edge.Reload(ctx); err != nil {
			log.Printf("[backend] nginx não recarregou após renovar certificados: %v", err)
		}
	}
}

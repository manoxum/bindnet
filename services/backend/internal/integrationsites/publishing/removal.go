package publishing

import (
	"context"
	"errors"
	"log"

	"bindnet/backend/internal/integrationsites/registry"
	"bindnet/backend/internal/integrationsites/sitespec"
	"bindnet/backend/internal/nginxsites"
)

// releaseCertificate remove um certificado que nenhum site usa ja (os
// curingas sao partilhados pelos sites da mesma stack).
func (s *Service) releaseCertificate(ctx context.Context, certName string) {
	var users int
	if err := s.DB.QueryRowContext(ctx, `SELECT count(*) FROM integration_sites WHERE cert_name = $1`, certName).Scan(&users); err != nil || users > 0 {
		return
	}
	if err := s.certs.Remove(ctx, certName); err != nil {
		log.Printf("[backend] falha ao remover o certificado %s: %v", certName, err)
	}
}

// Delete remove o site, o certificado e o registo. Sem registo, ainda
// remove um site antigo do KaxaFirme com a mesma referencia.
func (s *Service) Delete(ctx context.Context, tokenID, ref string) error {
	if !sitespec.RefPattern.MatchString(ref) {
		return errors.New("referência da publicação inválida")
	}
	name := sitespec.SiteName(ref)
	unlock := s.lock()
	defer unlock()
	current, err := registry.Load(ctx, s.DB, name)
	if err != nil {
		return err
	}
	if current != nil && current.TokenID != tokenID && s.tokenActive(ctx, current.TokenID) {
		return ErrNotOwner
	}
	legacy, _ := s.findLegacy(ref)
	for _, old := range legacy {
		_ = s.Edge.SetEnabled(ctx, old.name, false)
		_ = s.Edge.Delete(ctx, old.name)
	}
	if current != nil {
		if err := s.Edge.SetEnabled(ctx, name, false); err != nil && !errors.Is(err, nginxsites.ErrNotFound) {
			return err
		}
		if err := s.Edge.Delete(ctx, name); err != nil && !errors.Is(err, nginxsites.ErrNotFound) {
			return err
		}
		if err := registry.Delete(ctx, s.DB, name); err != nil {
			return err
		}
		if current.CertName != "" {
			s.releaseCertificate(ctx, current.CertName)
		}
	}
	s.sweepLegacyCertificates()
	return nil
}

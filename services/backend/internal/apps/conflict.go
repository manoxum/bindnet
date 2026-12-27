package apps

import (
	"context"
	"fmt"
	"log"
	"strings"

	"bindnet/backend/internal/apps/edgesite"
	"bindnet/backend/internal/nginxsites"
)

// ConflictSite e um site ativo do nginx que ja serve o dominio da aplicacao.
type ConflictSite struct {
	Name        string   `json:"name"`
	ServerNames []string `json:"serverNames"`
	ManagedBy   string   `json:"managedBy"`
}

// ConflictError diz que o dominio ja e servido por outros sites (ex.: uma
// integracao manual). O painel mostra-os e pede confirmacao para os
// substituir (Integrate com replace).
type ConflictError struct {
	Domain string         `json:"domain"`
	Sites  []ConflictSite `json:"sites"`
}

func (e *ConflictError) Error() string {
	names := make([]string, len(e.Sites))
	for i, site := range e.Sites {
		names[i] = site.Name
	}
	return fmt.Sprintf("%s já é servido pelo site %s do nginx", e.Domain, strings.Join(names, ", "))
}

func (e *ConflictError) Unwrap() error { return ErrConflict }

// conflictingSites devolve os sites ativos (que nao o desta aplicacao) com
// o dominio em server_name.
func (s *Service) conflictingSites(domain, appID string) ([]ConflictSite, error) {
	sites, err := s.sites.List()
	if err != nil {
		return nil, err
	}
	var conflicts []ConflictSite
	for _, site := range sites {
		if !site.Enabled || site.ManagedBy == "app:"+appID {
			continue
		}
		for _, name := range site.ServerNames {
			if strings.EqualFold(name, domain) {
				conflicts = append(conflicts, ConflictSite{Name: site.Name, ServerNames: site.ServerNames, ManagedBy: site.ManagedBy})
				break
			}
		}
	}
	return conflicts, nil
}

// replaceSites desativa os sites em conflito (o ficheiro fica em
// sites-available). Se um falhar, reativa os ja desativados.
func (s *Service) replaceSites(ctx context.Context, conflicts []ConflictSite) ([]string, error) {
	var names []string
	for _, site := range conflicts {
		names = append(names, site.Name)
	}
	if err := nginxsites.DisableSites(ctx, s.sites, names); err != nil {
		return nil, err
	}
	return names, nil
}

// restoreSites volta a ativar os sites substituidos.
func (s *Service) restoreSites(ctx context.Context, names []string) error {
	return nginxsites.EnableSites(ctx, s.sites, names)
}

// publish emite o certificado e grava/ativa o site da aplicacao.
func (s *Service) publish(ctx context.Context, appID, domain string, instance Scanned) error {
	if err := s.ensureCert(domain, []string{domain}); err != nil {
		return fmt.Errorf("certificado de %s: %w", domain, err)
	}
	if err := s.sites.Save(ctx, domain, edgesite.Content(appID, domain, instance.Container, instance.Port), true); err != nil {
		return fmt.Errorf("site de %s: %w", domain, err)
	}
	log.Printf("[backend] aplicação %s publicada em https://%s -> %s:%s", appID, domain, instance.Container, instance.Port)
	return nil
}

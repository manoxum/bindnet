package apps

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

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
	var replaced []string
	for _, site := range conflicts {
		if err := s.sites.SetEnabled(ctx, site.Name, false); err != nil {
			s.restoreSites(ctx, replaced)
			return nil, fmt.Errorf("desativar o site %s: %w", site.Name, err)
		}
		log.Printf("[backend] site %s desativado para dar lugar à aplicação", site.Name)
		replaced = append(replaced, site.Name)
	}
	return replaced, nil
}

// restoreSites volta a ativar sites substituidos; um site que entretanto
// foi apagado e ignorado. Devolve o primeiro erro, depois de tentar todos.
func (s *Service) restoreSites(ctx context.Context, names []string) error {
	var first error
	for _, name := range names {
		err := s.sites.SetEnabled(ctx, name, true)
		switch {
		case err == nil:
			log.Printf("[backend] site %s reativado", name)
		case errors.Is(err, nginxsites.ErrNotFound):
			log.Printf("[backend] site substituído %s já não existe; nada a reativar", name)
		default:
			log.Printf("[backend] não foi possível reativar o site %s: %v", name, err)
			if first == nil {
				first = fmt.Errorf("reativar o site %s: %w", name, err)
			}
		}
	}
	return first
}

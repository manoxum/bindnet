package node

import (
	"context"
	"fmt"

	"bindnet/backend/internal/pairing/model"
)

// Um celular emparelhado e um aparelho do dono: pode usar qualquer servico
// que este computador resolve (sites locais, expostos e os da malha que o dono
// deixa repartilhar), e nao so os expostos na malha como outro Bindnet.

// SetCatalog liga o catalogo (feito no arranque, depois de NewService).
func (s *Node) SetCatalog(c model.Catalog) { s.catalog = c }

func (s *Node) Resolvable(ctx context.Context) ([]model.ResolvedName, error) {
	if s.catalog == nil {
		return []model.ResolvedName{}, nil
	}
	return s.catalog(ctx)
}

// Offerable valida os nomes escolhidos para o outro lado e devolve a lista a
// anunciar: com all, todos os que este computador resolve agora.
func (s *Node) Offerable(ctx context.Context, p model.Pairing, all bool, services []string) ([]string, error) {
	if !p.Mobile {
		return services, s.CheckOwnServices(ctx, services)
	}
	if !all && len(services) == 0 {
		return []string{}, nil
	}
	resolved, err := s.Resolvable(ctx)
	if err != nil {
		return nil, err
	}
	known := make([]string, 0, len(resolved))
	for _, name := range resolved {
		known = append(known, name.Name)
	}
	if all {
		return known, nil
	}
	for _, service := range services {
		if !coversAny(resolved, service) {
			return nil, fmt.Errorf("%s não é um serviço que este computador resolva", service)
		}
	}
	return services, nil
}

// Offers decide se p pode usar host agora.
func (s *Node) Offers(ctx context.Context, p model.Pairing, host string) bool {
	if !p.OfferAll {
		return p.Offers(host)
	}
	resolved, err := s.Resolvable(ctx)
	return err == nil && p.Mobile && p.OfferEnabled && coversAny(resolved, host)
}

func coversAny(names []model.ResolvedName, host string) bool {
	for _, name := range names {
		if name.Covers(host) {
			return true
		}
	}
	return false
}

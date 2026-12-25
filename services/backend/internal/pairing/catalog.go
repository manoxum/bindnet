package pairing

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// Um celular emparelhado e um aparelho do dono: pode usar qualquer servico
// que este computador resolve (sites locais, expostos e os da malha que o dono
// deixa repartilhar), e nao so os expostos na malha como outro Bindnet.

// Origens de um nome resolvido por este computador.
const (
	NameLocal   = "local"
	NameExposed = "exposed"
	NameMesh    = "mesh"
)

// ResolvedName e um nome que o nginx deste computador atende. Com Subdomains
// atende tambem tudo abaixo dele; TLS diz se tem site em HTTPS.
type ResolvedName struct {
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Subdomains bool   `json:"subdomains"`
	TLS        bool   `json:"tls"`
}

// Covers informa se este nome atende host.
func (n ResolvedName) Covers(host string) bool {
	return host == n.Name || (n.Subdomains && strings.HasSuffix(host, "."+n.Name))
}

// Catalog devolve os nomes que este computador resolve (ver meshtunnel).
type Catalog func(context.Context) ([]ResolvedName, error)

// SetCatalog liga o catalogo (feito no arranque, depois de NewService).
func (s *Service) SetCatalog(c Catalog) { s.catalog = c }

var errOfferAll = errors.New("só um celular pode receber todos os serviços deste computador")

func (s *Service) resolvable(ctx context.Context) ([]ResolvedName, error) {
	if s.catalog == nil {
		return []ResolvedName{}, nil
	}
	return s.catalog(ctx)
}

// offerable valida os nomes escolhidos para o outro lado e devolve a lista a
// anunciar: com all, todos os que este computador resolve agora.
func (s *Service) offerable(ctx context.Context, p Pairing, all bool, services []string) ([]string, error) {
	if !p.Mobile {
		return services, s.checkOwnServices(ctx, services)
	}
	if !all && len(services) == 0 {
		return []string{}, nil
	}
	resolved, err := s.resolvable(ctx)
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

// offers decide se p pode usar host agora.
func (s *Service) offers(ctx context.Context, p Pairing, host string) bool {
	if !p.OfferAll {
		return p.Offers(host)
	}
	resolved, err := s.resolvable(ctx)
	return err == nil && p.Mobile && p.OfferEnabled && coversAny(resolved, host)
}

func coversAny(names []ResolvedName, host string) bool {
	for _, name := range names {
		if name.Covers(host) {
			return true
		}
	}
	return false
}

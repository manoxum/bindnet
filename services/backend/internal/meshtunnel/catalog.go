package meshtunnel

import (
	"context"
	"sort"
	"strings"

	"bindnet/backend/internal/meshtunnel/entrances"
	"bindnet/backend/internal/meshtunnel/localsites"
	"bindnet/backend/internal/meshtunnel/tunnels"
	"bindnet/backend/internal/meshtunnel/zones"
	"bindnet/backend/internal/pairing"
)

// Catalog junta tudo o que este computador resolve e o nginx de borda atende:
// os sites locais (*.local.com, .local...), os servicos expostos na malha e os
// de outros Bindnets que os donos deixam repartilhar. E o que um celular
// emparelhado pode usar (ver pairing.ResolvedName).
func (s *Service) Catalog(ctx context.Context) ([]pairing.ResolvedName, error) {
	byKey := map[string]pairing.ResolvedName{}
	add := func(name pairing.ResolvedName) {
		if !strings.Contains(name.Name, ".") || !zones.DomainPattern.MatchString(name.Name) || zones.Under(name.Name, "localhost") || zones.Under(name.Name, "bindnet.internal") {
			return
		}
		if known, ok := byKey[name.Name]; ok {
			name.Subdomains, name.TLS = name.Subdomains || known.Subdomains, name.TLS || known.TLS
			if known.Kind != pairing.NameLocal {
				name.Kind = known.Kind
			}
		}
		byKey[name.Name] = name
	}
	exposed, err := entrances.LoadExposed(ctx, s.db)
	if err != nil {
		return nil, err
	}
	for _, name := range exposed {
		add(pairing.ResolvedName{Name: name.Name, Kind: pairing.NameExposed, Subdomains: name.Subdomains, TLS: true})
	}
	remote, err := s.resharedNames(ctx)
	if err != nil {
		return nil, err
	}
	for _, name := range remote {
		add(pairing.ResolvedName{Name: name, Kind: pairing.NameMesh, Subdomains: true, TLS: true})
	}
	for _, name := range localsites.Names(s.root) {
		add(name)
	}
	names := make([]pairing.ResolvedName, 0, len(byKey))
	for _, name := range byKey {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool { return names[i].Name < names[j].Name })
	return names, nil
}

// resharedNames sao os servicos de outros Bindnets com tunel aqui que o dono
// deixa repartilhar; sem essa permissao, o celular nao os recebe.
func (s *Service) resharedNames(ctx context.Context) ([]string, error) {
	if s.pairings == nil {
		return nil, nil
	}
	tunnels, err := tunnels.List(ctx, s.db)
	if err != nil || len(tunnels) == 0 {
		return nil, err
	}
	live, err := s.pairings.Live(ctx)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, p := range live {
		for _, name := range p.PeerOfferReshare {
			for _, tunnel := range tunnels {
				if pairing.PeerReshares(p, name) && zones.Under(name, tunnel.Domain) {
					names = append(names, name)
					break
				}
			}
		}
	}
	return names, nil
}

// phoneNames devolve o catalogo quando ha um celular ligado a este no; sem
// nenhum, os sites do canal nao abrem nomes locais a ninguem.
func (s *Service) phoneNames(ctx context.Context) ([]entrances.Name, []entrances.Name, error) {
	if s.pairings == nil {
		return nil, nil, nil
	}
	live, err := s.pairings.Live(ctx)
	if err != nil {
		return nil, nil, err
	}
	for _, p := range live {
		if !p.Mobile {
			continue
		}
		catalog, err := s.Catalog(ctx)
		if err != nil {
			return nil, nil, err
		}
		names, plain := entrances.ConcreteNames(catalog, func(pairing.ResolvedName) bool { return true }), entrances.ConcreteNames(catalog, func(n pairing.ResolvedName) bool { return !n.TLS })
		return names, plain, nil
	}
	return nil, nil, nil
}

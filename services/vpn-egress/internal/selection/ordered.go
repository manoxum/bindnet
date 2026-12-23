package selection

import (
	"bindnet/vpn-egress/internal/providers"
	"bindnet/vpn-egress/internal/vpngate"
	"fmt"
	"strings"
)

func (p Policy) normalizeOrdered() (Policy, error) {
	if p.ProfileID != "" || p.ServerID != "" || len(p.Countries) > 0 || len(p.Sources) == 0 || len(p.Sources) > maxSources {
		return p, fmt.Errorf("invalid ordered policy")
	}
	seen, sources := map[string]bool{}, []Source{}
	for _, source := range p.Sources {
		switch source.Kind {
		case "country":
			source.Value = vpngate.CountryCode(source.Value)
			if len(source.Value) != 2 || source.Value[0] < 'A' || source.Value[0] > 'Z' || source.Value[1] < 'A' || source.Value[1] > 'Z' {
				return p, fmt.Errorf("invalid country code")
			}
		case "profile":
			if _, err := (Policy{Mode: "profile", ProfileID: source.Value}).Normalize(); err != nil {
				return p, err
			}
		default:
			return p, fmt.Errorf("invalid source kind")
		}
		if key := source.Kind + "=" + source.Value; !seen[key] {
			seen[key] = true
			sources = append(sources, source)
		}
	}
	seenProvider, list := map[string]bool{}, []string{}
	for _, id := range p.Providers {
		id = strings.ToLower(strings.TrimSpace(id))
		if id != "manual" && !providers.Known(id) {
			return p, fmt.Errorf("unknown provider")
		}
		if !seenProvider[id] {
			seenProvider[id] = true
			list = append(list, id)
		}
	}
	p.Sources, p.Providers = sources, list
	return p, nil
}

// Tier devolve a posicao (prioridade, 0 = mais alta) da primeira fonte que
// admite o servidor, ou -1. Fontes de pais respeitam o filtro de provedores.
func (p Policy) Tier(s vpngate.Server) int {
	for index, source := range p.Sources {
		switch source.Kind {
		case "country":
			if strings.EqualFold(source.Value, s.Country) && p.providerAllowed(s) {
				return index
			}
		case "profile":
			if s.ID == source.Value {
				return index
			}
		}
	}
	return -1
}

func (p Policy) providerAllowed(s vpngate.Server) bool {
	if len(p.Providers) == 0 {
		return true
	}
	id := providers.ID(s)
	for _, allowed := range p.Providers {
		if allowed == id {
			return true
		}
	}
	return false
}

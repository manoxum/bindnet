// Package selection confines each request to its chosen verified VPN exit.
package selection

import (
	"bindnet/vpn-egress/internal/vpngate"
	"fmt"
	"sort"
	"strings"
)

type Policy struct {
	Mode      string   `json:"mode"`
	ProfileID string   `json:"profileId,omitempty"`
	ServerID  string   `json:"serverId,omitempty"`
	Countries []string `json:"countries,omitempty"`
	// Mode "ordered": fontes por ordem de prioridade (a 1.ª que tiver um
	// candidato disponivel ganha) e provedores permitidos para as fontes de pais.
	Sources   []Source `json:"sources,omitempty"`
	Providers []string `json:"providers,omitempty"`
}

// Source e uma fonte de saida: Kind "country" (Value = codigo de 2 letras) ou
// "profile" (Value = id do perfil .ovpn importado).
type Source struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

const maxSources = 32

func (p Policy) Normalize() (Policy, error) {
	if p.Mode == "" {
		p.Mode = "automatic"
	}
	switch p.Mode {
	case "automatic":
		if p.ProfileID != "" || p.ServerID != "" || len(p.Countries) > 0 {
			return p, fmt.Errorf("automatic policy has constraints")
		}
	case "profile":
		if p.ProfileID == "" || len(p.ProfileID) > 96 || strings.ContainsAny(p.ProfileID, "/\\.\x00") || p.ServerID != "" || len(p.Countries) > 0 {
			return p, fmt.Errorf("invalid profile policy")
		}
	case "server":
		if p.ProfileID != "" || len(p.Countries) > 0 || p.ServerID == "" || len(p.ServerID) > 160 {
			return p, fmt.Errorf("invalid server policy")
		}
		for _, char := range p.ServerID {
			if !(char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9' || strings.ContainsRune("._-", char)) {
				return p, fmt.Errorf("invalid server ID")
			}
		}
	case "countries":
		if p.ProfileID != "" || p.ServerID != "" || len(p.Countries) == 0 || len(p.Countries) > 249 {
			return p, fmt.Errorf("invalid country policy")
		}
		seen := map[string]bool{}
		countries := []string{}
		for _, country := range p.Countries {
			country = vpngate.CountryCode(country)
			if len(country) != 2 || country[0] < 'A' || country[0] > 'Z' || country[1] < 'A' || country[1] > 'Z' {
				return p, fmt.Errorf("invalid country code")
			}
			if !seen[country] {
				countries = append(countries, country)
				seen[country] = true
			}
		}
		sort.Strings(countries)
		p.Countries = countries
	case "ordered":
		return p.normalizeOrdered()
	default:
		return p, fmt.Errorf("VPN policy must be automatic, profile, server, countries or ordered")
	}
	return p, nil
}

func (p Policy) Key() string {
	key := p.Mode + ":" + p.ProfileID + ":" + p.ServerID + ":" + strings.Join(p.Countries, ",")
	if p.Mode == "ordered" {
		for _, source := range p.Sources {
			key += "|" + source.Kind + "=" + source.Value
		}
		key += "#" + strings.Join(p.Providers, ",")
	}
	return key
}
func (p Policy) Matches(s vpngate.Server) bool {
	switch p.Mode {
	case "", "automatic":
		return true
	case "profile":
		return s.ID == p.ProfileID
	case "server":
		return s.ID == p.ServerID
	case "countries":
		for _, country := range p.Countries {
			if strings.EqualFold(country, s.Country) {
				return true
			}
		}
	case "ordered":
		return p.Tier(s) >= 0
	}
	return false
}

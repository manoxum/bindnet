// Package vpn liga o painel ao vpn-egress (perfis, tuneis, provedores) e
// decide que clientes do hotspot saem por que tunel. Nao importa o pacote
// hotspot: o ciclo de reconciliacao dele chama o gancho deste pacote.
package vpn

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// Policy e a politica de saida de um dispositivo. Mode "direct" = sem VPN;
// "dynamic" usa um perfil dinamico do painel; os restantes sao os do
// vpn-egress (automatic, profile, server, countries).
type Policy struct {
	Mode      string   `json:"mode"`
	ProfileID string   `json:"profileId,omitempty"`
	ServerID  string   `json:"serverId,omitempty"`
	Countries []string `json:"countries,omitempty"`
	// DynamicID aponta para um perfil dinamico (mode "dynamic"). Antes de ir ao
	// vpn-egress o painel resolve-o numa politica "ordered" (Sources+Providers).
	DynamicID string   `json:"dynamicId,omitempty"`
	Sources   []Source `json:"sources,omitempty"`
	Providers []string `json:"providers,omitempty"`
}

var (
	idPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,160}$`)
	// profileIDPattern e o do vpn-egress (selection.Policy): sem ponto, ate 96.
	profileIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,96}$`)
)

// Normalize valida e devolve a politica limpa (campos de outros modos zerados).
func (p Policy) Normalize() (Policy, error) {
	switch p.Mode {
	case "", "direct":
		return Policy{Mode: "direct"}, nil
	case "automatic":
		return Policy{Mode: "automatic"}, nil
	case "profile":
		if !profileIDPattern.MatchString(p.ProfileID) {
			return Policy{}, fmt.Errorf("perfil invalido")
		}
		return Policy{Mode: "profile", ProfileID: p.ProfileID}, nil
	case "server":
		if !idPattern.MatchString(p.ServerID) {
			return Policy{}, fmt.Errorf("servidor invalido")
		}
		return Policy{Mode: "server", ServerID: p.ServerID}, nil
	case "dynamic":
		if !dynamicIDPattern.MatchString(p.DynamicID) {
			return Policy{}, fmt.Errorf("perfil dinamico invalido")
		}
		return Policy{Mode: "dynamic", DynamicID: p.DynamicID}, nil
	case "countries":
		if len(p.Countries) == 0 || len(p.Countries) > 249 {
			return Policy{}, fmt.Errorf("indique de 1 a 249 paises")
		}
		clean := make([]string, 0, len(p.Countries))
		for _, c := range p.Countries {
			c = strings.ToUpper(strings.TrimSpace(c))
			if len(c) != 2 || c[0] < 'A' || c[0] > 'Z' || c[1] < 'A' || c[1] > 'Z' {
				return Policy{}, fmt.Errorf("codigo de pais invalido: %q", c)
			}
			clean = append(clean, c)
		}
		return Policy{Mode: "countries", Countries: clean}, nil
	}
	return Policy{}, fmt.Errorf("modo de VPN invalido: %q", p.Mode)
}

// UsesVPN diz se o modo passa por um tunel.
func (p Policy) UsesVPN() bool { return p.Mode != "" && p.Mode != "direct" }

func parsePolicy(raw string) Policy {
	var p Policy
	if json.Unmarshal([]byte(raw), &p) != nil {
		return Policy{Mode: "direct"}
	}
	if clean, err := p.Normalize(); err == nil {
		return clean
	}
	return Policy{Mode: "direct"}
}

func encodePolicy(p Policy) string {
	data, _ := json.Marshal(p)
	return string(data)
}

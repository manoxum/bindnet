package policies

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
)

var DynamicIDPattern = regexp.MustCompile(`^dyn-[a-f0-9]{12}$`)

// Source e uma fonte de saida de um perfil dinamico: um pais ("country", codigo
// de 2 letras) ou um perfil .ovpn importado ("profile", id no vpn-egress). A
// posicao na lista e a prioridade (a primeira com candidato disponivel ganha).
type Source struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

// DynamicProfile e um perfil de VPN do painel: fontes por prioridade mais os
// provedores publicos permitidos para as fontes de pais.
type DynamicProfile struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Sources   []Source `json:"sources"`
	Providers []string `json:"providers"`
}

var knownProviders = map[string]bool{"vpngate": true, "vpnbook": true, "riseup": true, "coopvpn": true}

func (d DynamicProfile) Validate() (DynamicProfile, error) {
	d.Name = strings.TrimSpace(d.Name)
	if d.Name == "" || len(d.Name) > 80 {
		return d, fmt.Errorf("indique um nome (ate 80 caracteres)")
	}
	if len(d.Sources) == 0 || len(d.Sources) > 32 {
		return d, fmt.Errorf("indique de 1 a 32 fontes")
	}
	seen, sources := map[string]bool{}, make([]Source, 0, len(d.Sources))
	for _, s := range d.Sources {
		switch s.Kind {
		case "country":
			clean, err := Policy{Mode: "countries", Countries: []string{s.Value}}.Normalize()
			if err != nil {
				return d, err
			}
			s.Value = clean.Countries[0]
		case "profile":
			if !profileIDPattern.MatchString(s.Value) {
				return d, fmt.Errorf("perfil importado invalido")
			}
		default:
			return d, fmt.Errorf("tipo de fonte invalido: %q", s.Kind)
		}
		if key := s.Kind + "=" + s.Value; !seen[key] {
			seen[key] = true
			sources = append(sources, s)
		}
	}
	d.Sources = sources
	providers := []string{}
	for _, id := range d.Providers {
		id = strings.ToLower(strings.TrimSpace(id))
		if !knownProviders[id] {
			return d, fmt.Errorf("provedor desconhecido: %q", id)
		}
		providers = append(providers, id)
	}
	d.Providers = providers
	return d, nil
}

// Resolve devolve a politica "ordered" que o vpn-egress entende.
func (d DynamicProfile) Resolve() Policy {
	return Policy{Mode: "ordered", Sources: d.Sources, Providers: d.Providers}
}

func NewDynamicID() string {
	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	return "dyn-" + hex.EncodeToString(buf)
}

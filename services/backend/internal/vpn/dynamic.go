package vpn

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

var dynamicIDPattern = regexp.MustCompile(`^dyn-[a-f0-9]{12}$`)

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

func (d DynamicProfile) validate() (DynamicProfile, error) {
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

func newDynamicID() string {
	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	return "dyn-" + hex.EncodeToString(buf)
}

// ListDynamic devolve os perfis dinamicos por nome.
func ListDynamic(ctx context.Context, db *sql.DB) (map[string]DynamicProfile, []DynamicProfile, error) {
	rows, err := db.QueryContext(ctx, `SELECT id, name, sources, providers FROM vpn_dynamic_profiles ORDER BY lower(name), id`)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	byID, list := map[string]DynamicProfile{}, []DynamicProfile{}
	for rows.Next() {
		var d DynamicProfile
		var sources, providers string
		if err := rows.Scan(&d.ID, &d.Name, &sources, &providers); err != nil {
			return nil, nil, err
		}
		if json.Unmarshal([]byte(sources), &d.Sources) != nil {
			d.Sources = []Source{}
		}
		if json.Unmarshal([]byte(providers), &d.Providers) != nil || d.Providers == nil {
			d.Providers = []string{}
		}
		byID[d.ID] = d
		list = append(list, d)
	}
	return byID, list, rows.Err()
}

func saveDynamic(ctx context.Context, db *sql.DB, d DynamicProfile) error {
	sources, _ := json.Marshal(d.Sources)
	providers, _ := json.Marshal(d.Providers)
	_, err := db.ExecContext(ctx, `
		INSERT INTO vpn_dynamic_profiles (id, name, sources, providers, updated_at) VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP)
		ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name, sources = EXCLUDED.sources,
			providers = EXCLUDED.providers, updated_at = CURRENT_TIMESTAMP`, d.ID, d.Name, string(sources), string(providers))
	return err
}

func dynamicExists(ctx context.Context, db *sql.DB, id string) (bool, error) {
	var n int
	err := db.QueryRowContext(ctx, `SELECT count(*) FROM vpn_dynamic_profiles WHERE id = $1`, id).Scan(&n)
	return n > 0, err
}

// dynamicInUse conta onde o perfil esta em uso (padrao do hotspot + dispositivos),
// para recusar apagar um perfil de que alguem depende.
func dynamicInUse(ctx context.Context, db *sql.DB, id string) (int, error) {
	n := 0
	settings, err := LoadSettings(ctx, db)
	if err != nil {
		return 0, err
	}
	if settings.DefaultPolicy.Mode == "dynamic" && settings.DefaultPolicy.DynamicID == id {
		n++
	}
	overrides, err := DeviceOverrides(ctx, db)
	if err != nil {
		return 0, err
	}
	for _, p := range overrides {
		if p.Mode == "dynamic" && p.DynamicID == id {
			n++
		}
	}
	return n, nil
}

func deleteDynamic(ctx context.Context, db *sql.DB, id string) error {
	_, err := db.ExecContext(ctx, `DELETE FROM vpn_dynamic_profiles WHERE id = $1`, id)
	return err
}

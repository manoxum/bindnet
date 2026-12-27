package entrances

import (
	"context"
	"database/sql"
	"regexp"
	"sort"
	"strings"

	"bindnet/backend/internal/meshtunnel/zones"
	"bindnet/backend/internal/pairing"
)

func ConcreteNames(catalog []pairing.ResolvedName, keep func(pairing.ResolvedName) bool) []Name {
	var names []Name
	for _, entry := range catalog {
		if !keep(entry) {
			continue
		}
		names = append(names, Name{Name: entry.Name})
		if entry.Subdomains {
			names = append(names, Name{Name: entry.Name, Subdomains: true})
		}
	}
	return names
}

// Name e um nome que o gateway aceita em X-Bindnet-Host; com
// Subdomains aceita so os subdominios (server_name *.nome) - o nome em si so
// entra se tambem for um nome concreto.
type Name struct {
	Name       string
	Subdomains bool
}

// OwnNames devolve os nomes concretos que o gateway encaminha: os
// expostos na malha e os server_name do nginx dentro das zonas proprias
// (DOMAINS), fora dos TLDs locais. Nunca um sufixo inteiro da zona: um nome
// sem site proprio cairia no default_server do nginx (painel, portal...).
func OwnNames(domains []string, exposed []Name, hosts, wildcards, localTLDs []string) []Name {
	var own []string
	for _, domain := range domains {
		if zone := strings.ToLower(strings.Trim(strings.TrimSpace(domain), ".")); strings.Contains(zone, ".") {
			own = append(own, zone)
		}
	}
	seen := map[Name]bool{}
	var names []Name
	add := func(candidate Name, needOwnZone bool) {
		candidate.Name = strings.ToLower(strings.Trim(strings.TrimSpace(candidate.Name), "."))
		if !strings.Contains(candidate.Name, ".") || !zones.DomainPattern.MatchString(candidate.Name) || seen[candidate] {
			return
		}
		for _, tld := range localTLDs {
			if zones.Under(candidate.Name, tld) {
				return
			}
		}
		if needOwnZone && !underAny(candidate.Name, own) {
			return
		}
		seen[candidate] = true
		names = append(names, candidate)
	}
	for _, name := range exposed {
		add(Name{Name: name.Name}, false)
		if name.Subdomains {
			add(name, false)
		}
	}
	for _, host := range hosts {
		add(Name{Name: host}, true)
	}
	for _, zone := range wildcards {
		add(Name{Name: strings.TrimPrefix(zone, "*."), Subdomains: true}, true)
	}
	sort.Slice(names, func(i, j int) bool {
		if names[i].Name != names[j].Name {
			return names[i].Name < names[j].Name
		}
		return !names[i].Subdomains
	})
	return names
}

func underAny(name string, own []string) bool {
	for _, zone := range own {
		if zones.Under(name, zone) {
			return true
		}
	}
	return false
}

// pattern monta a regex (ancorada) dos nomes aceites.
func pattern(names []Name) string {
	parts := make([]string, len(names))
	for i, name := range names {
		parts[i] = regexp.QuoteMeta(name.Name)
		if name.Subdomains {
			parts[i] = `(?:[a-z0-9-]+\.)+` + parts[i]
		}
	}
	return "^(?:" + strings.Join(parts, "|") + ")$"
}

// LoadExposed le os nomes expostos na malha (mesh_exposures); os de
// zona (wildcard) cobrem tambem os subdominios.
func LoadExposed(ctx context.Context, db *sql.DB) ([]Name, error) {
	rows, err := db.QueryContext(ctx, `SELECT fqdn, wildcard FROM mesh_exposures ORDER BY fqdn`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var names []Name
	for rows.Next() {
		var name Name
		if err := rows.Scan(&name.Name, &name.Subdomains); err != nil {
			return nil, err
		}
		name.Name = strings.ToLower(strings.TrimSpace(name.Name))
		names = append(names, name)
	}
	return names, rows.Err()
}

// MergeNames junta as duas listas sem repetir.
func MergeNames(first, second []Name) []Name {
	seen := map[Name]bool{}
	var merged []Name
	for _, name := range append(append([]Name(nil), first...), second...) {
		if !seen[name] {
			seen[name] = true
			merged = append(merged, name)
		}
	}
	return merged
}

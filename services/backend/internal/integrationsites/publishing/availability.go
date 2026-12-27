package publishing

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"bindnet/backend/internal/integrationsites/registry"
	"bindnet/backend/internal/integrationsites/sitespec"
	"bindnet/backend/internal/nginxsites"
)

var serverNameDirective = regexp.MustCompile(`(?m)^\s*server_name\s+([^;]+);`)

// Availability verifica os dominios contra os sites ativos. ref (opcional) e
// a publicacao a editar: o seu proprio site nao conta.
func (s *Service) Availability(ctx context.Context, tokenID, ref string, domains []string) ([]Availability, error) {
	name := ""
	var legacy []legacySite
	if ref != "" {
		name = sitespec.SiteName(ref)
		var err error
		if legacy, err = s.findLegacy(ref); err != nil {
			return nil, err
		}
	}
	return s.availability(ctx, tokenID, name, legacy, domains)
}

func (s *Service) availability(ctx context.Context, tokenID, name string, legacy []legacySite, domains []string) ([]Availability, error) {
	skip := map[string]bool{name: true}
	for _, old := range legacy {
		skip[old.name] = true
	}
	sites, err := s.Edge.List()
	if err != nil {
		return nil, err
	}
	var active []ConflictSite
	for _, site := range sites {
		if skip[site.Name] || !site.Enabled {
			continue
		}
		entry := ConflictSite{Name: site.Name, ServerNames: uniqueLower(site.ServerNames)}
		// So os sites que respondem por um dos dominios precisam do dono.
		if slices.ContainsFunc(domains, func(d string) bool { return slices.Contains(entry.ServerNames, d) }) {
			if entry.Reason, err = s.blockedReason(ctx, tokenID, site); err != nil {
				return nil, err
			}
			entry.Replaceable = entry.Reason == ""
			active = append(active, entry)
		}
	}
	// conf.d tambem serve sites (painel, servicos locais): o nginx escolheria
	// um dos dois em silencio.
	files, _ := filepath.Glob(filepath.Join(s.root, "conf.d", "*.conf"))
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		var names []string
		for _, m := range serverNameDirective.FindAllStringSubmatch(string(content), -1) {
			names = append(names, strings.Fields(m[1])...)
		}
		active = append(active, ConflictSite{Name: "conf.d/" + filepath.Base(file), ServerNames: uniqueLower(names), Reason: blockedConfig})
	}
	out := make([]Availability, 0, len(domains))
	for _, domain := range domains {
		item := Availability{Domain: domain, Reserved: sitespec.ReservedDomain(domain), Sites: []ConflictSite{}}
		for _, site := range active {
			if slices.Contains(site.ServerNames, domain) {
				item.Sites = append(item.Sites, site)
			}
		}
		item.Available = !item.Reserved && len(item.Sites) == 0
		out = append(out, item)
	}
	return out, nil
}

// blockedReason diz por que um site nao pode ser substituido ("" = pode).
func (s *Service) blockedReason(ctx context.Context, tokenID string, site nginxsites.Site) (string, error) {
	switch {
	case site.ManagedBy == "bindnet":
		return blockedBindnet, nil
	case strings.HasPrefix(site.ManagedBy, "app:"):
		return blockedApp, nil
	case strings.HasPrefix(site.Name, "kxf-"):
		owner, err := registry.Load(ctx, s.DB, site.Name)
		if err != nil {
			return "", err
		}
		if owner != nil && owner.TokenID != tokenID && s.tokenActive(ctx, owner.TokenID) {
			return blockedIntegration, nil
		}
	}
	return "", nil
}

// sitesToReplace devolve os sites a desativar. Recusa (409) se algum dos
// ocupados nao foi confirmado em replace ou nao pode ser substituido: um site
// que apareceu depois da confirmacao nunca e desativado sem o utilizador saber.
func (s *Service) sitesToReplace(ctx context.Context, tokenID, name string, legacy []legacySite, domains, replace []string) ([]string, error) {
	checks, err := s.availability(ctx, tokenID, name, legacy, domains)
	if err != nil {
		return nil, err
	}
	var names []string
	var refused []Availability
	for _, check := range checks {
		blocked := false
		for _, site := range check.Sites {
			if !site.Replaceable || !slices.Contains(replace, site.Name) {
				blocked = true
			} else if !slices.Contains(names, site.Name) {
				names = append(names, site.Name)
			}
		}
		if blocked {
			refused = append(refused, check)
		}
	}
	if len(refused) > 0 {
		return nil, &ConflictError{Domains: refused}
	}
	return names, nil
}

func uniqueLower(names []string) []string {
	out := []string{}
	for _, name := range names {
		if name = strings.ToLower(name); !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

package integrationsites

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Sites escritos por versoes antigas do KaxaFirme diretamente no nginx
// (docker exec): primeira linha "# kaxafirme-publication:<id>" e
// certificados em /etc/nginx/ssl/kxf-<sha256>/ ou, nas mais antigas,
// /etc/nginx/ssl/kaxafirme-<id da publicacao>/.

type legacySite struct{ name string }

var legacyCertDir = regexp.MustCompile(`^(kxf-[0-9a-f]{40,64}|kaxafirme-c[a-z0-9]{20,32})$`)

func legacyMarker(ref string) string { return "# kaxafirme-publication:" + ref }

func (s *Service) findLegacy(ref string) ([]legacySite, error) {
	sites, err := s.edge.List()
	if err != nil {
		return nil, err
	}
	var out []legacySite
	for _, site := range sites {
		if site.Name == SiteName(ref) {
			continue
		}
		content, err := s.edge.Read(site.Name)
		if err != nil {
			continue
		}
		if first, _, _ := strings.Cut(content, "\n"); first == legacyMarker(ref) {
			out = append(out, legacySite{name: site.Name})
		}
	}
	return out, nil
}

// checkConflicts recusa dominios que ja sejam server_name exato de outro
// site ativo (o nginx ignoraria um dos dois em silencio).
func (s *Service) checkConflicts(name string, legacy []legacySite, domains []string) error {
	skip := map[string]bool{name: true}
	for _, old := range legacy {
		skip[old.name] = true
	}
	sites, err := s.edge.List()
	if err != nil {
		return err
	}
	wanted := map[string]bool{}
	for _, d := range domains {
		wanted[d] = true
	}
	for _, site := range sites {
		if skip[site.Name] || !site.Enabled {
			continue
		}
		for _, server := range site.ServerNames {
			if wanted[strings.ToLower(server)] {
				return fmt.Errorf("%w: %s (site %s)", ErrConflict, server, site.Name)
			}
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
		for _, m := range serverNameDirective.FindAllStringSubmatch(string(content), -1) {
			for _, server := range strings.Fields(m[1]) {
				if wanted[strings.ToLower(server)] {
					return fmt.Errorf("%w: %s (conf.d/%s)", ErrConflict, server, filepath.Base(file))
				}
			}
		}
	}
	return nil
}

var serverNameDirective = regexp.MustCompile(`(?m)^\s*server_name\s+([^;]+);`)

// sweepLegacyCertificates apaga as pastas ssl/kxf-<sha256> e
// ssl/kaxafirme-<id> que nenhum
// ficheiro de sites-available referencia (certificados de publicacoes ja
// removidas ou adotadas).
func (s *Service) sweepLegacyCertificates() {
	entries, err := os.ReadDir(filepath.Join(s.root, "ssl"))
	if err != nil {
		return
	}
	sites, err := s.edge.List()
	if err != nil {
		return
	}
	var all strings.Builder
	for _, site := range sites {
		if content, err := s.edge.Read(site.Name); err == nil {
			all.WriteString(content)
		}
	}
	referenced := all.String()
	for _, entry := range entries {
		if entry.IsDir() && legacyCertDir.MatchString(entry.Name()) && !strings.Contains(referenced, "/ssl/"+entry.Name()+"/") {
			_ = os.RemoveAll(filepath.Join(s.root, "ssl", entry.Name()))
		}
	}
}

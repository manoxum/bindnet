package publishing

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"bindnet/backend/internal/integrationsites/sitespec"
)

// Sites escritos por versoes antigas do KaxaFirme diretamente no nginx
// (docker exec): primeira linha "# kaxafirme-publication:<id>" e
// certificados em /etc/nginx/ssl/kxf-<sha256>/ ou, nas mais antigas,
// /etc/nginx/ssl/kaxafirme-<id da publicacao>/.

type legacySite struct{ name string }

var legacyCertDir = regexp.MustCompile(`^(kxf-[0-9a-f]{40,64}|kaxafirme-c[a-z0-9]{20,32})$`)

func legacyMarker(ref string) string { return "# kaxafirme-publication:" + ref }

func (s *Service) findLegacy(ref string) ([]legacySite, error) {
	sites, err := s.Edge.List()
	if err != nil {
		return nil, err
	}
	var out []legacySite
	for _, site := range sites {
		if site.Name == sitespec.SiteName(ref) {
			continue
		}
		content, err := s.Edge.Read(site.Name)
		if err != nil {
			continue
		}
		if first, _, _ := strings.Cut(content, "\n"); first == legacyMarker(ref) {
			out = append(out, legacySite{name: site.Name})
		}
	}
	return out, nil
}

// sweepLegacyCertificates apaga as pastas ssl/kxf-<sha256> e
// ssl/kaxafirme-<id> que nenhum
// ficheiro de sites-available referencia (certificados de publicacoes ja
// removidas ou adotadas).
func (s *Service) sweepLegacyCertificates() {
	entries, err := os.ReadDir(filepath.Join(s.root, "ssl"))
	if err != nil {
		return
	}
	sites, err := s.Edge.List()
	if err != nil {
		return
	}
	var all strings.Builder
	for _, site := range sites {
		if content, err := s.Edge.Read(site.Name); err == nil {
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

package nginxsites

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"bindnet/backend/internal/nginxconf"
)

var serverNames = regexp.MustCompile(`(?m)^[^#\n]*\bserver_name\s+([^;]+);`)

// Site resume um arquivo de sites-available.
type Site struct {
	Name        string   `json:"name"`
	Enabled     bool     `json:"enabled"`
	ServerNames []string `json:"serverNames"`
	ManagedBy   string   `json:"managedBy"`
	Size        int64    `json:"size"`
}

// ManagedBy identifica quem gerou o site pela primeira linha.
func ManagedBy(content string) string {
	first := strings.TrimSpace(strings.SplitN(content, "\n", 2)[0])
	switch {
	case strings.HasPrefix(first, "# kaxafirme-publication:"):
		return "kaxafirme"
	case strings.HasPrefix(first, AppMarkerPrefix):
		return "app:" + strings.TrimSpace(strings.TrimPrefix(first, AppMarkerPrefix))
	case strings.HasPrefix(first, "# Gerado pelo Bindnet"):
		return "bindnet"
	}
	return ""
}

func parseServerNames(content string) []string {
	var names []string
	for _, match := range serverNames.FindAllStringSubmatch(content, -1) {
		for _, name := range strings.Fields(match[1]) {
			names = append(names, strings.Trim(name, "\"'"))
		}
	}
	return names
}

// List devolve os sites de sites-available, mais os links de
// sites-enabled sem arquivo correspondente (marcados como ativos).
func (m *Manager) List() ([]Site, error) {
	entries, err := os.ReadDir(filepath.Join(m.root, "sites-available"))
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	sites := []Site{}
	for _, entry := range entries {
		if entry.IsDir() || !validName(entry.Name()) {
			continue
		}
		content, err := nginxconf.ReadSite(m.root, m.availablePath(entry.Name()))
		if err != nil {
			continue
		}
		_, linkErr := os.Lstat(m.enabledPath(entry.Name()))
		sites = append(sites, Site{
			Name:        entry.Name(),
			Enabled:     linkErr == nil,
			ServerNames: parseServerNames(string(content)),
			ManagedBy:   ManagedBy(string(content)),
			Size:        int64(len(content)),
		})
	}
	sort.Slice(sites, func(i, j int) bool { return sites[i].Name < sites[j].Name })
	return sites, nil
}

// Read devolve o conteudo de um site.
func (m *Manager) Read(name string) (string, error) {
	if !validName(name) {
		return "", ErrInvalid
	}
	content, err := nginxconf.ReadSite(m.root, m.availablePath(name))
	if os.IsNotExist(err) {
		return "", ErrNotFound
	}
	return string(content), err
}

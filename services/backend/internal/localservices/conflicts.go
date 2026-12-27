package localservices

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"bindnet/backend/internal/nginxconf"
)

var serverNames = regexp.MustCompile(`(?m)\bserver_name\s+([^;]+);`)

func conflicts(root string, s site) (bool, error) {
	// Só os sites ativos reservam um hostname; arquivos desativados são preservados.
	var paths []string
	for _, dir := range []string{"sites-enabled", "conf.d"} {
		entries, err := os.ReadDir(filepath.Join(root, dir))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return false, err
		}
		for _, entry := range entries {
			if entry.IsDir() || (dir == "conf.d" && !strings.HasSuffix(entry.Name(), ".conf")) {
				continue
			}
			paths = append(paths, filepath.Join(root, dir, entry.Name()))
		}
	}
	for _, path := range paths {
		content, err := nginxconf.ReadSite(root, path)
		if os.IsNotExist(err) {
			continue // link partido no nginx-ui: o nginx tambem nao o carrega
		}
		if err != nil {
			return false, err
		}
		// Ignora comentários antes de ler server_name.
		lines := strings.Split(string(content), "\n")
		for i, line := range lines {
			lines[i] = strings.SplitN(line, "#", 2)[0]
		}
		for _, match := range serverNames.FindAllStringSubmatch(strings.Join(lines, "\n"), -1) {
			for _, existing := range strings.Fields(match[1]) {
				for _, domain := range s.domains {
					existing = strings.Trim(strings.ToLower(existing), "\"'")
					wildcard := strings.HasPrefix(existing, "*.") && strings.HasSuffix(domain, existing[1:])
					if existing == domain || wildcard {
						return true, nil
					}
				}
			}
		}
	}
	return false, nil
}

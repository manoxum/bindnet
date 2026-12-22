package exposure

import (
	"bindnet/backend/internal/nginxconf"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const siteFilePrefix = "bindnet-expose-"

var (
	serverNamePattern = regexp.MustCompile(`\bserver_name\s+([^;]+);`)
	listenTLSPattern  = regexp.MustCompile(`\blisten\s+[^;]*(\b443\b|\bssl\b)[^;]*;`)
	serverBlockStart  = regexp.MustCompile(`\bserver\s*\{`)
)

func stripComments(raw string) string {
	lines := strings.Split(raw, "\n")
	for i, line := range lines {
		lines[i] = strings.SplitN(line, "#", 2)[0]
	}
	return strings.Join(lines, "\n")
}

// serverBlocks devolve o texto de cada bloco "server { ... }" (por contagem
// de chaves; suficiente para os arquivos de site do nginx-ui).
func serverBlocks(content string) []string {
	var blocks []string
	for _, loc := range serverBlockStart.FindAllStringIndex(content, -1) {
		depth := 0
		for i := loc[1] - 1; i < len(content); i++ {
			if content[i] == '{' {
				depth++
			} else if content[i] == '}' {
				depth--
				if depth == 0 {
					blocks = append(blocks, content[loc[0]:i+1])
					break
				}
			}
		}
	}
	return blocks
}

func blockNames(block string) []string {
	var names []string
	for _, match := range serverNamePattern.FindAllStringSubmatch(block, -1) {
		for _, token := range strings.Fields(match[1]) {
			names = append(names, strings.Trim(strings.ToLower(token), "\"'"))
		}
	}
	return names
}

// enabledSites lista os arquivos de site ativos do nginx.
func enabledSites(root string) ([]string, error) {
	var paths []string
	for _, dir := range []string{"sites-enabled", "conf.d"} {
		entries, err := os.ReadDir(filepath.Join(root, dir))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if entry.IsDir() || (dir == "conf.d" && !strings.HasSuffix(entry.Name(), ".conf")) {
				continue
			}
			paths = append(paths, filepath.Join(root, dir, entry.Name()))
		}
	}
	return paths, nil
}

// matchesName diz se um server_name do nginx atende name. Para uma zona
// (wildcard=true) so conta a declaracao curinga ("*.name" ou ".name").
func matchesName(existing, name string, wildcard bool) bool {
	if wildcard {
		return existing == "*."+name || existing == "."+name
	}
	if existing == name || existing == "."+name {
		return true
	}
	return strings.HasPrefix(existing, "*.") && strings.HasSuffix(name, existing[1:])
}

// siteInfo percorre os sites ativos e diz se name (host, ou zona com
// wildcard) ja e atendido por algum site que nao seja uma exposicao do
// Bindnet, e se esse site tem TLS.
func siteInfo(root, name string, wildcard bool) (used bool, tls bool, err error) {
	paths, err := enabledSites(root)
	if err != nil {
		return false, false, err
	}
	for _, path := range paths {
		if strings.HasPrefix(filepath.Base(path), siteFilePrefix) {
			continue
		}
		content, err := nginxconf.ReadSite(root, path)
		if os.IsNotExist(err) {
			continue // link partido: o nginx tambem nao carrega este site
		}
		if err != nil {
			return false, false, err
		}
		for _, block := range serverBlocks(stripComments(string(content))) {
			for _, existing := range blockNames(block) {
				if !matchesName(existing, name, wildcard) {
					continue
				}
				used = true
				if listenTLSPattern.MatchString(block) {
					tls = true
				}
			}
		}
	}
	return used, tls, nil
}

func siteFileName(fqdn string) string {
	return siteFilePrefix + fqdn
}

// writeSite grava o site em sites-available e ativa-o em sites-enabled.
func writeSite(root, fqdn, content string) error {
	for _, dir := range []string{"sites-available", "sites-enabled"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0755); err != nil {
			return err
		}
	}
	name := siteFileName(fqdn)
	if err := os.WriteFile(filepath.Join(root, "sites-available", name), []byte(content), 0644); err != nil {
		return err
	}
	link := filepath.Join(root, "sites-enabled", name)
	if _, err := os.Lstat(link); err == nil {
		return nil
	}
	// Link relativo funciona tanto no backend quanto no container Nginx.
	return os.Symlink("../sites-available/"+name, link)
}

func removeSite(root, fqdn string) error {
	name := siteFileName(fqdn)
	for _, path := range []string{filepath.Join(root, "sites-enabled", name), filepath.Join(root, "sites-available", name)} {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("falha ao remover %s: %w", path, err)
		}
	}
	return nil
}

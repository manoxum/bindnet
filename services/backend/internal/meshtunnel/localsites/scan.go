// Package localsites le os sites ativos do nginx de borda, bloco a bloco, para saber
// que nomes locais existem e quais atendem em HTTPS.
package localsites

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"bindnet/backend/internal/pairing"
)

var (
	serverNameLine = regexp.MustCompile(`(?m)(?:^|[;{}])\s*server_name\s+([^;]+);`)
	tlsListenLine  = regexp.MustCompile(`(?m)(?:^|[;{}])\s*listen\s+[^;]*\b(443|ssl)\b`)
	nginxComment   = regexp.MustCompile(`(?m)(^|\s)#.*$`)
)

// Names le os server_name dos sites ativos, bloco a bloco, para saber
// quais atendem em HTTPS (os que so tem porta 80 sao pedidos em HTTP).
func Names(root string) []pairing.ResolvedName {
	files, _ := filepath.Glob(filepath.Join(root, "sites-enabled", "*"))
	extra, _ := filepath.Glob(filepath.Join(root, "conf.d", "*.conf"))
	var names []pairing.ResolvedName
	for _, file := range append(files, extra...) {
		data, err := readSite(root, file)
		if err != nil {
			continue
		}
		for _, block := range serverBlocks(nginxComment.ReplaceAllString(string(data), "")) {
			tls := tlsListenLine.MatchString(block)
			for _, match := range serverNameLine.FindAllStringSubmatch(block, -1) {
				for _, token := range strings.Fields(strings.ToLower(match[1])) {
					name, wildcard := strings.CutPrefix(token, "*.")
					names = append(names, pairing.ResolvedName{Name: name, Kind: pairing.NameLocal, Subdomains: wildcard, TLS: tls})
				}
			}
		}
	}
	return names
}

// readSite segue as ligacoes de sites-enabled: muitas apontam para
// /etc/nginx/..., caminho do contentor do nginx e nao do backend.
func readSite(root, file string) ([]byte, error) {
	if target, err := os.Readlink(file); err == nil {
		if rel, ok := strings.CutPrefix(target, "/etc/nginx/"); ok {
			file = filepath.Join(root, rel)
		}
	}
	return os.ReadFile(file)
}

var serverOpening = regexp.MustCompile(`(^|[\s;}])server\s*\{`)

// serverBlocks separa os blocos server { ... } contando as chavetas.
func serverBlocks(config string) []string {
	var blocks []string
	for {
		opening := serverOpening.FindStringIndex(config)
		if opening == nil {
			return blocks
		}
		config = config[opening[1]:]
		depth, end := 1, len(config)
		for i := 0; i < len(config) && depth > 0; i++ {
			switch config[i] {
			case '{':
				depth++
			case '}':
				if depth--; depth == 0 {
					end = i
				}
			}
		}
		blocks = append(blocks, config[:end])
		config = config[end:]
	}
}

package providers

import (
	"fmt"
	"strings"
)

// A API v5 devolve blocos inline OpenVPN (<key>, <cert>, <ca>); v3 devolve
// PEM simples. Só removemos estes três delimitadores, nunca diretivas ou HTML.
func unwrapLEAPBundle(raw string) (string, error) {
	rest := strings.TrimSpace(raw)
	if !strings.HasPrefix(rest, "<") {
		return raw, nil
	}
	seen := map[string]bool{}
	out := []string{}
	for rest != "" {
		tag := ""
		for _, name := range []string{"key", "cert", "ca"} {
			if strings.HasPrefix(rest, "<"+name+">") {
				tag = name
				break
			}
		}
		if tag == "" || seen[tag] {
			return "", fmt.Errorf("bloco inline LEAP desconhecido ou duplicado")
		}
		seen[tag] = true
		rest = strings.TrimPrefix(rest, "<"+tag+">")
		end := strings.Index(rest, "</"+tag+">")
		if end < 0 {
			return "", fmt.Errorf("bloco inline LEAP incompleto")
		}
		content := strings.TrimSpace(rest[:end])
		if !strings.HasPrefix(content, "-----BEGIN ") || strings.ContainsAny(content, "<>") {
			return "", fmt.Errorf("conteúdo inline LEAP inválido")
		}
		out = append(out, content)
		rest = strings.TrimSpace(rest[end+len(tag)+3:])
	}
	return strings.Join(out, "\n") + "\n", nil
}

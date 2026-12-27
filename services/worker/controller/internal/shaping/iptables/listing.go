package iptables

import (
	"os/exec"
	"strings"
)

// Listing devolve "iptables -S <chain>" (regras em ordem), ou
// "" em erro - usado para ler comentarios e posicoes de jump.
func Listing(chain string) string {
	output, err := exec.Command("iptables", "-w", "-S", chain).CombinedOutput()
	if err != nil {
		return ""
	}
	return string(output)
}

func Comments(chain string) []string {
	var comments []string
	for _, line := range strings.Split(Listing(chain), "\n") {
		if idx := strings.Index(line, "--comment "); idx >= 0 {
			comments = append(comments, ParseComment(line[idx+len("--comment "):]))
		}
	}
	return comments
}

// ParseComment extrai o valor do comentario de um trecho de
// "iptables -S", que vem entre aspas (ex.: `"bniso:drop" -j DROP`).
func ParseComment(rest string) string {
	rest = strings.TrimSpace(rest)
	if strings.HasPrefix(rest, "\"") {
		if end := strings.Index(rest[1:], "\""); end >= 0 {
			return rest[1 : 1+end]
		}
	}
	return strings.Fields(rest)[0]
}

func EqualStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

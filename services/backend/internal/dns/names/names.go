// Package names normaliza e valida nomes e zonas DNS, com as mesmas regras do
// dns-provider.
package names

import (
	"strings"
)

// NormalizeZone descarta prefixos wildcard ("*.", "**.", ".") e o
// ponto final, igual ao normalizeZone do dns-provider.
func NormalizeZone(value string) string {
	name := strings.ToLower(strings.TrimSpace(value))
	name = strings.TrimLeft(name, "*.")
	return strings.TrimSuffix(name, ".")
}

func ValidDomain(domain string) bool {
	for _, label := range strings.Split(domain, ".") {
		if label == "" || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return false
		}
		for _, r := range label {
			if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
				return false
			}
		}
	}
	return true
}

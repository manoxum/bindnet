package sitespec

import (
	"slices"
	"strings"
)

// reservedAliases sao servicos do proprio Bindnet: um token de integracao
// nunca pode apontar um site para eles.
var reservedAliases = map[string]bool{
	"backend": true, "frontend": true, "worker": true, "postgres": true, "mongo": true, "redis": true,
	"minio": true, "nginx": true, "nginx-ui": true, "gateway": true, "dns-provider": true, "migration": true,
}

// reservedNames sao nomes do painel/portal que nenhuma integracao cobre.
var reservedNames = []string{"bindnet.local.com", "admin.bindnet.local.com", "nginx.local.com"}

func validDNS(value string) bool {
	if value == "" || len(value) > 253 {
		return false
	}
	for _, label := range strings.Split(value, ".") {
		if !labelPattern.MatchString(label) {
			return false
		}
	}
	return true
}

// validDomain aceita nomes com pelo menos um ponto e, no maximo, um
// curinga "*." no inicio sobre um sufixo com 3+ labels
// (*.stack.local.com, nunca *.local.com).
func validDomain(domain string) bool {
	if strings.HasPrefix(domain, "*.") {
		rest := domain[2:]
		return validDNS(rest) && strings.Count(rest, ".") >= 2
	}
	return validDNS(domain) && strings.Contains(domain, ".")
}

// covers diz se o padrao (exato ou *.sufixo) cobre o nome.
func covers(pattern, name string) bool {
	if pattern == name {
		return true
	}
	if strings.HasPrefix(pattern, "*.") {
		suffix := pattern[1:]
		return strings.HasSuffix(name, suffix) && len(name) > len(suffix)
	}
	return false
}

// ReservedDomain diz se o dominio (ou curinga) cobre um nome do painel.
func ReservedDomain(domain string) bool {
	return slices.ContainsFunc(reservedNames, func(name string) bool { return covers(domain, name) })
}

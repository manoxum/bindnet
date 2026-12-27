// Package zones delimita os nomes da malha: que zonas podem ganhar tunel, que nomes
// sao deste no e que enderecos publicos servem de gateway.
package zones

import (
	"strings"
)

// Scope limita os nomes que podem ganhar tunel. O tunel emite com a CA
// deste no (confiada pelo browser) um certificado para cada zona remota:
// sem este filtro, um vizinho que anunciasse google.com ou o TLD local
// faria o painel emitir um certificado valido para esses nomes.
type Scope struct {
	roots []string // raizes da malha: so nomes estritamente abaixo delas
	local []string // zonas e TLDs deste no e nomes servidos pelo nginx local
}

func Under(name, zone string) bool {
	return name == zone || strings.HasSuffix(name, "."+zone)
}

// New deriva as raizes da malha de DOMAINS: uma zona concreta
// (xcosta.bnet.com) da a raiz bnet.com; uma raiz larga declarada sem ponto
// (bnet) vale tal como esta. Um pai de um so rotulo (costa.bnet -> bnet) so
// conta quando declarado, para nunca aceitar um TLD publico inteiro.
func New(domains []string, local []string) Scope {
	s := Scope{local: append([]string(nil), local...)}
	for _, raw := range domains {
		zone := strings.ToLower(strings.Trim(strings.TrimSpace(raw), "."))
		if zone == "" {
			continue
		}
		if !strings.Contains(zone, ".") {
			s.roots = append(s.roots, zone)
			continue
		}
		s.local = append(s.local, zone)
		if parent := zone[strings.Index(zone, ".")+1:]; strings.Contains(parent, ".") {
			s.roots = append(s.roots, parent)
		}
	}
	return s
}

func (s Scope) Allows(domain string) bool {
	inMesh := false
	for _, root := range s.roots {
		if domain != root && Under(domain, root) {
			inMesh = true
			break
		}
	}
	if !inMesh {
		return false
	}
	for _, name := range s.local {
		if Under(domain, name) || Under(name, domain) {
			return false
		}
	}
	return true
}

// Covers informa se host cai na malha (raizes) ou nos nomes locais.
func (s Scope) Covers(host string) bool {
	for _, zone := range append(append([]string(nil), s.roots...), s.local...) {
		if Under(host, zone) {
			return true
		}
	}
	return false
}

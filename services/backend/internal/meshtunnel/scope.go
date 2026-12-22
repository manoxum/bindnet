package meshtunnel

import "strings"

// scope limita os nomes que podem ganhar tunel. O tunel emite com a CA
// deste no (confiada pelo browser) um certificado para cada zona remota:
// sem este filtro, um vizinho que anunciasse google.com ou o TLD local
// faria o painel emitir um certificado valido para esses nomes.
type scope struct {
	roots []string // raizes da malha: so nomes estritamente abaixo delas
	local []string // zonas e TLDs deste no e nomes servidos pelo nginx local
}

func under(name, zone string) bool {
	return name == zone || strings.HasSuffix(name, "."+zone)
}

// meshScope deriva as raizes da malha de DOMAINS: uma zona concreta
// (xcosta.bnet.com) da a raiz bnet.com; uma raiz larga declarada sem ponto
// (bnet) vale tal como esta. Um pai de um so rotulo (costa.bnet -> bnet) so
// conta quando declarado, para nunca aceitar um TLD publico inteiro.
func meshScope(domains []string, local []string) scope {
	s := scope{local: append([]string(nil), local...)}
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

func (s scope) allows(domain string) bool {
	inMesh := false
	for _, root := range s.roots {
		if domain != root && under(domain, root) {
			inMesh = true
			break
		}
	}
	if !inMesh {
		return false
	}
	for _, name := range s.local {
		if under(domain, name) || under(name, domain) {
			return false
		}
	}
	return true
}

// covers informa se host cai na malha (raizes) ou nos nomes locais.
func (s scope) covers(host string) bool {
	for _, zone := range append(append([]string(nil), s.roots...), s.local...) {
		if under(host, zone) {
			return true
		}
	}
	return false
}

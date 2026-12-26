// Package integrationsites e a API pela qual aplicacoes integradas (o
// KaxaFirme) publicam sites no nginx de borda: o Bindnet valida, gera a
// configuracao, emite e renova o certificado da CA local, regista o site
// (integration_sites) e remove tudo quando a aplicacao pede. A aplicacao
// nunca escreve no /etc/nginx nem envia configuracao nginx crua.
package integrationsites

import (
	"errors"
	"net"
	"regexp"
	"slices"
	"strings"
)

// Route e o subconjunto das rotas do KaxaFirme aceite pelo Bindnet: o
// mesmo destino do site, sem diretivas livres.
type Route struct {
	Path        string `json:"path"`
	Match       string `json:"match,omitempty"`   // prefix (padrao) | exact
	Profile     string `json:"profile,omitempty"` // http | sse | websocket | static | upload
	ReadTimeout int    `json:"readTimeout,omitempty"`
	SendTimeout int    `json:"sendTimeout,omitempty"`
	BodySize    int    `json:"bodySize,omitempty"` // MiB
}

// Spec e o pedido de publicacao de um site.
type Spec struct {
	Ref               string   `json:"ref"` // id da publicacao na aplicacao
	Domains           []string `json:"domains"`
	Alias             string   `json:"alias"`
	Port              int      `json:"port"`
	SSL               string   `json:"ssl"` // none | bindnet
	ForceHTTPS        bool     `json:"forceHttps"`
	ClientMaxBodySize int      `json:"clientMaxBodySize,omitempty"` // MiB, padrao 100
	ConnectTimeout    int      `json:"connectTimeout,omitempty"`    // s, padrao 10
	ReadTimeout       int      `json:"readTimeout,omitempty"`       // s, padrao 3600
	SendTimeout       int      `json:"sendTimeout,omitempty"`       // s, padrao 3600
	Websocket         *bool    `json:"websocket,omitempty"`         // padrao true
	Routes            []Route  `json:"routes,omitempty"`
	// Wildcard ("*.loja.local.com") pede um certificado partilhado pelos
	// sites da mesma stack em vez de um por site; cobre todos os dominios.
	Wildcard string `json:"wildcard,omitempty"`
}

var (
	refPattern   = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	labelPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)
	pathPattern  = regexp.MustCompile(`^/[A-Za-z0-9._~\-/]*$`)
	profiles     = map[string]bool{"http": true, "sse": true, "websocket": true, "static": true, "upload": true}
)

// reservedAliases sao servicos do proprio Bindnet: um token de integracao
// nunca pode apontar um site para eles.
var reservedAliases = map[string]bool{
	"backend": true, "frontend": true, "worker": true, "postgres": true, "mongo": true, "redis": true,
	"minio": true, "nginx": true, "nginx-ui": true, "gateway": true, "dns-provider": true, "migration": true,
}

// reservedNames sao nomes do painel/portal que nenhuma integracao cobre.
var reservedNames = []string{"bindnet.local.com", "admin.bindnet.local.com", "nginx.local.com"}

// CertificateFor devolve o nome e os dominios do certificado do site:
// o proprio site ou, com Wildcard, o certificado partilhado da stack.
func CertificateFor(s Spec, site string) (name string, domains []string) {
	if s.Wildcard == "" {
		return site, s.Domains
	}
	return "kxf-wild-" + strings.ReplaceAll(s.Wildcard[2:], ".", "-"), []string{s.Wildcard, s.Wildcard[2:]}
}

// SiteName e o nome do ficheiro no nginx, escolhido pelo Bindnet.
func SiteName(ref string) string { return "kxf-" + strings.ToLower(ref) }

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

// reservedDomain diz se o dominio (ou curinga) cobre um nome do painel.
func reservedDomain(domain string) bool {
	return slices.ContainsFunc(reservedNames, func(name string) bool { return covers(domain, name) })
}

func seconds(v int) bool { return v == 0 || (v >= 1 && v <= 86400) }

// Validate normaliza e valida o pedido.
func (s *Spec) Validate() error {
	if !refPattern.MatchString(s.Ref) {
		return errors.New("referência da publicação inválida")
	}
	s.Alias = strings.ToLower(strings.TrimSpace(s.Alias))
	if net.ParseIP(s.Alias) != nil || !validDNS(s.Alias) || reservedAliases[s.Alias] || strings.HasPrefix(s.Alias, "bindnet-") {
		return errors.New("alias de destino inválido ou reservado ao Bindnet")
	}
	if s.Port < 1 || s.Port > 65535 {
		return errors.New("porta de destino inválida")
	}
	if len(s.Domains) == 0 || len(s.Domains) > 100 {
		return errors.New("indique entre 1 e 100 domínios")
	}
	seen := map[string]bool{}
	for i, raw := range s.Domains {
		domain := strings.ToLower(strings.TrimSpace(raw))
		if !validDomain(domain) || seen[domain] {
			return errors.New("domínio inválido ou repetido: " + domain)
		}
		if reservedDomain(domain) {
			return errors.New("domínio reservado ao Bindnet: " + domain)
		}
		seen[domain] = true
		s.Domains[i] = domain
	}
	if s.Wildcard != "" {
		s.Wildcard = strings.ToLower(strings.TrimSpace(s.Wildcard))
		if !strings.HasPrefix(s.Wildcard, "*.") || !validDomain(s.Wildcard) || s.SSL != "bindnet" {
			return errors.New("certificado curinga inválido (use *.stack.zona com SSL do Bindnet)")
		}
		if reservedDomain(s.Wildcard) {
			return errors.New("curinga reservado ao Bindnet: " + s.Wildcard)
		}
		for _, d := range s.Domains {
			if !covers(s.Wildcard, strings.TrimPrefix(d, "*.")) && d != s.Wildcard && d != s.Wildcard[2:] {
				return errors.New("o curinga não cobre o domínio " + d)
			}
		}
	}
	if s.SSL != "none" && s.SSL != "bindnet" {
		return errors.New("modo SSL inválido (none ou bindnet)")
	}
	if s.SSL == "none" && s.ForceHTTPS {
		return errors.New("redirecionamento HTTPS requer SSL")
	}
	if s.ClientMaxBodySize < 0 || s.ClientMaxBodySize > 10240 || s.ConnectTimeout < 0 || s.ConnectTimeout > 600 ||
		!seconds(s.ReadTimeout) || !seconds(s.SendTimeout) {
		return errors.New("opções do nginx fora dos limites")
	}
	if len(s.Routes) > 50 {
		return errors.New("no máximo 50 rotas")
	}
	routes := map[string]bool{}
	for i := range s.Routes {
		r := &s.Routes[i]
		if r.Match == "" {
			r.Match = "prefix"
		}
		if r.Profile == "" {
			r.Profile = "http"
		}
		key := r.Match + ":" + r.Path
		if !pathPattern.MatchString(r.Path) || strings.Contains(r.Path, "..") || (r.Match != "prefix" && r.Match != "exact") ||
			!profiles[r.Profile] || routes[key] || !seconds(r.ReadTimeout) || !seconds(r.SendTimeout) || r.BodySize < 0 || r.BodySize > 10240 {
			return errors.New("rota inválida: " + r.Path)
		}
		routes[key] = true
	}
	return nil
}

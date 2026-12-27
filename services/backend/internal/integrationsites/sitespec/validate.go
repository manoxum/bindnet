package sitespec

import (
	"errors"
	"net"
	"regexp"
	"strings"
)

var (
	RefPattern   = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	labelPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)
	pathPattern  = regexp.MustCompile(`^/[A-Za-z0-9._~\-/]*$`)
	profiles     = map[string]bool{"http": true, "sse": true, "websocket": true, "static": true, "upload": true}
)

func seconds(v int) bool { return v == 0 || (v >= 1 && v <= 86400) }

// Validate normaliza e valida o pedido.
func (s *Spec) Validate() error {
	if !RefPattern.MatchString(s.Ref) {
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
		if ReservedDomain(domain) {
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
		if ReservedDomain(s.Wildcard) {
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
	return s.validateRoutes()
}

// validateRoutes normaliza e valida as rotas por caminho.
func (s *Spec) validateRoutes() error {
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

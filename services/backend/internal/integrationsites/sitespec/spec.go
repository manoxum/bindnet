// Package sitespec define, valida e renderiza o pedido de publicacao de um site.
package sitespec

import (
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

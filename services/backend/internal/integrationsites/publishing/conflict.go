package publishing

import (
	"errors"
	"fmt"
	"strings"
)

// Motivos por que um site em conflito nao pode ser substituido por uma
// integracao.
const (
	blockedBindnet     = "bindnet"     // gerado pelo Bindnet (malha, tuneis)
	blockedApp         = "app"         // aplicacao integrada pelo painel
	blockedConfig      = "config"      // conf.d: nao se desativa por link
	blockedIntegration = "integration" // site de outro token ainda valido
)

// ConflictSite e um site ativo que ja serve um dominio pedido.
type ConflictSite struct {
	Name        string   `json:"name"`
	ServerNames []string `json:"serverNames"`
	Replaceable bool     `json:"replaceable"`
	Reason      string   `json:"reason,omitempty"`
}

// Availability diz se um dominio esta livre no nginx de borda.
type Availability struct {
	Domain    string         `json:"domain"`
	Available bool           `json:"available"`
	Reserved  bool           `json:"reserved,omitempty"`
	Sites     []ConflictSite `json:"sites"`
}

// ConflictError leva os dominios ocupados, para a aplicacao pedir
// confirmacao e repetir o pedido com replace.
type ConflictError struct{ Domains []Availability }

func (e *ConflictError) Error() string {
	var parts []string
	for _, d := range e.Domains {
		for _, site := range d.Sites {
			parts = append(parts, fmt.Sprintf("%s (site %s)", d.Domain, site.Name))
		}
	}
	return ErrConflict.Error() + ": " + strings.Join(parts, ", ")
}

func (e *ConflictError) Unwrap() error { return ErrConflict }

var (
	ErrNotOwner = errors.New("este site pertence a outra integração")
	ErrConflict = errors.New("domínio já usado por outro site do nginx")
)

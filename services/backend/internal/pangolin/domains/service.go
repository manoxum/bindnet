package domains

import (
	"net/http"

	"bindnet/backend/internal/pangolin/accounts"
	"bindnet/backend/internal/pangolin/api"
)

// Service mostra os dominios publicos que uma conta pode usar.
type Service struct{ *accounts.Service }

func New(base *accounts.Service) *Service { return &Service{base} }

// RegisterRoutes: dominios proprios e gratuitos.
func (s *Service) RegisterRoutes(mux *http.ServeMux) {
	s.Register(mux, "GET /api/tunnels/domains", s.listDomains)
	s.Register(mux, "GET /api/tunnels/domain-options", s.listDomainOptions)
}
func (s *Service) listDomains(w http.ResponseWriter, r *http.Request, c *api.Client) error {
	domains, err := c.Domains(r.Context())
	if err != nil {
		return err
	}
	accounts.WriteJSON(w, domains)
	return nil
}

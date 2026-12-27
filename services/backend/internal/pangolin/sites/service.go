package sites

import (
	"net/http"

	"bindnet/backend/internal/pangolin/accounts"
	"bindnet/backend/internal/pangolin/publication"
	"bindnet/backend/internal/pangolin/resources"
	"bindnet/backend/internal/pangolin/sites/connectors"
)

// Service cria sites com o seu conector e o primeiro recurso publicado.
type Service struct {
	*accounts.Service
	connectors *connectors.Service
	resources  *resources.Service
	progress   publication.Tracker
}

func New(base *accounts.Service, connectors *connectors.Service, resources *resources.Service) *Service {
	return &Service{Service: base, connectors: connectors, resources: resources}
}

// RegisterRoutes: sites e progresso da publicacao.
func (s *Service) RegisterRoutes(mux *http.ServeMux) {
	s.Register(mux, "GET /api/tunnels/sites", s.listSites)
	s.Register(mux, "GET /api/tunnels/publication-status", s.publicationStatus)
	s.Register(mux, "POST /api/tunnels/sites", s.createSite)
	s.Register(mux, "DELETE /api/tunnels/sites/{id}", s.deleteSite)
}

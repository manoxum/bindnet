package resources

import (
	"net/http"

	"bindnet/backend/internal/pangolin/accounts"
	"bindnet/backend/internal/pangolin/resources/previews"
)

// Service gere os recursos publicos criados pelo Bindnet.
type Service struct {
	*accounts.Service
	previews *previews.Service
}

func New(base *accounts.Service, previews *previews.Service) *Service {
	return &Service{Service: base, previews: previews}
}

// RegisterRoutes: listar, criar, ativar e remover recursos.
func (s *Service) RegisterRoutes(mux *http.ServeMux) {
	s.Register(mux, "GET /api/tunnels/resources", s.listResources)
	s.Register(mux, "POST /api/tunnels/resources", s.createResource)
	s.Register(mux, "PATCH /api/tunnels/resources/{id}", s.updateResource)
	s.Register(mux, "DELETE /api/tunnels/resources/{id}", s.deleteResource)
}

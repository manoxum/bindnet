package destinations

import (
	"net/http"

	"bindnet/backend/internal/pangolin/accounts"
)

// Service muda o site nginx local que um recurso entrega.
type Service struct {
	*accounts.Service
	// meshGateway e o gateway reverso da malha (pode ser nil em testes).
	meshGateway MeshGateway
}

func New(base *accounts.Service) *Service {
	return &Service{Service: base}
}

// RegisterRoutes: destinos e gateway da malha.
func (s *Service) RegisterRoutes(mux *http.ServeMux) {
	s.Register(mux, "GET /api/tunnels/resources/{id}/targets", s.listTargets)
	s.Register(mux, "PATCH /api/tunnels/resources/{id}/destination", s.updateDestination)
	s.Register(mux, "PUT /api/tunnels/resources/{id}/mesh-gateway", s.useAsMeshGateway)
}

package connectors

import (
	"net/http"

	"bindnet/backend/internal/pangolin/accounts"
)

// Service liga e recupera os conectores Newt dos sites geridos.
type Service struct{ *accounts.Service }

func New(base *accounts.Service) *Service { return &Service{base} }

// RegisterRoutes: estado e arranque dos conectores.
func (s *Service) RegisterRoutes(mux *http.ServeMux) {
	s.Register(mux, "GET /api/tunnels/sites/{id}/status", s.connectorStatus)
	s.Register(mux, "POST /api/tunnels/sites/{id}/start", s.startConnector)
	s.Register(mux, "POST /api/tunnels/sites/{id}/stop", s.stopConnector)
}

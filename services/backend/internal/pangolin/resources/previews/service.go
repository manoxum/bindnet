package previews

import (
	"net/http"

	"bindnet/backend/internal/pangolin/accounts"
)

// Service trata da validade dos links de pre-visualizacao.
type Service struct{ *accounts.Service }

func New(base *accounts.Service) *Service { return &Service{base} }

// RegisterRoutes: validade de um recurso.
func (s *Service) RegisterRoutes(mux *http.ServeMux) {
	s.Register(mux, "PUT /api/tunnels/resources/{id}/expiry", s.setResourceExpiry)
}

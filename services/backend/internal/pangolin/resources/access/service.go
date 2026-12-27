package access

import (
	"net/http"

	"bindnet/backend/internal/pangolin/accounts"
)

// Service gere quem acede a um recurso: autenticacao, regras e mTLS.
type Service struct{ *accounts.Service }

func New(base *accounts.Service) *Service { return &Service{base} }

// RegisterRoutes: autenticacao, regras, mTLS e configuracoes.
func (s *Service) RegisterRoutes(mux *http.ServeMux) {
	s.Register(mux, "GET /api/tunnels/access-options/{kind}", s.accessOptions)
	s.Register(mux, "GET /api/tunnels/resources/{id}/access/{kind}", s.resourceAccess)
	s.Register(mux, "POST /api/tunnels/resources/{id}/auth-methods/{method}", s.updateAuthMethod)
	s.Register(mux, "GET /api/tunnels/resources/{id}/mtls", s.mtlsCertificates)
	s.Register(mux, "POST /api/tunnels/resources/{id}/mtls", s.mtlsCertificates)
	s.Register(mux, "DELETE /api/tunnels/resources/{id}/mtls/{certificateId}", s.mtlsCertificates)
	s.Register(mux, "GET /api/tunnels/resources/{id}/settings", s.getResourceSettings)
	s.Register(mux, "PATCH /api/tunnels/resources/{id}/settings", s.updateResourceSettings)
	s.Register(mux, "GET /api/tunnels/resources/{id}/rules", s.resourceRules)
	s.Register(mux, "POST /api/tunnels/resources/{id}/rules", s.resourceRules)
	s.Register(mux, "PATCH /api/tunnels/resources/{id}/rules/{ruleId}", s.resourceRules)
	s.Register(mux, "DELETE /api/tunnels/resources/{id}/rules/{ruleId}", s.resourceRules)
}

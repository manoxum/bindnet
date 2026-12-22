package meshtunnel

import (
	"encoding/json"
	"net/http"

	"bindnet/backend/internal/auth"
)

// RegisterRoutes expoe a lista dos tuneis locais ativos (so leitura: os
// tuneis seguem as rotas da malha sozinhos).
func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, s *Service) {
	mux.HandleFunc("GET /api/mesh/tunnels", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		tunnels, err := s.List(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(tunnels)
	}))
}

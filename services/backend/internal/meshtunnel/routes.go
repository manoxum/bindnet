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
	mux.HandleFunc("GET /api/mesh/gateway", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		gateway, err := s.Gateway(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(gateway)
	}))
	// Deixar de usar o gateway nao mexe no recurso Pangolin: o destino dele
	// continua no dominio do gateway ate o operador o mudar no Pangolin.
	mux.HandleFunc("DELETE /api/mesh/gateway", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		if err := s.ClearGateway(r.Context()); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
}

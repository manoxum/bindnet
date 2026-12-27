package mobile

import (
	"net/http"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/pairing/respond"
)

// RegisterRoutes regista o convite (QR) e os servicos a libertar.
func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, s *Phones) {
	mux.HandleFunc("GET /api/mesh/mobile-services", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		names, err := s.Resolvable(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respond.JSON(w, http.StatusOK, names)
	}))
	mux.HandleFunc("GET /api/mesh/mobile-invite", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		invite, err := s.Invite(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		respond.JSON(w, http.StatusOK, invite)
	}))
}

// RegisterPeerRoutes regista o que o celular chama sem sessao.
func RegisterPeerRoutes(mux *http.ServeMux, s *Phones) {
	registerCertificateRoute(mux, s)
	// O celular (que nao recebe ligacoes) le aqui a decisao do dono.
	mux.HandleFunc("GET /api/mesh/pairing/{id}/accept", func(w http.ResponseWriter, r *http.Request) {
		reply, status := s.Accepted(r.Context(), r.PathValue("id"))
		if status != http.StatusOK {
			http.Error(w, "emparelhamento desconhecido", status)
			return
		}
		respond.JSON(w, http.StatusOK, reply)
	})
}

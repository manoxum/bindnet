package inbound

import (
	"net/http"

	"bindnet/backend/internal/pairing/access"
	"bindnet/backend/internal/pairing/mobile"
	"bindnet/backend/internal/pairing/respond"
)

// RegisterPeerRoutes regista a API publica entre nos (assinada depois de ativo).
func RegisterPeerRoutes(mux *http.ServeMux, s *Inbound, phones *mobile.Phones, gate *access.Gate) {
	mobile.RegisterPeerRoutes(mux, phones)
	registerInbox(mux, s)
	mux.HandleFunc("GET /api/mesh/pairing/{id}/status", func(w http.ResponseWriter, r *http.Request) {
		message, p, signed, status := s.Status(r.Context(), r, r.PathValue("id"))
		if status != http.StatusOK {
			http.Error(w, "emparelhamento desconhecido", status)
			return
		}
		writeSignedStatus(w, r, message, p, signed)
	})
	// Aviso assinado do outro lado: algo mudou la, sincronizar ja.
	mux.HandleFunc("POST /api/mesh/pairing/{id}/changed", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(s.Notice(r.Context(), r, r.PathValue("id")))
	})
	mux.HandleFunc("GET /api/mesh/pairing/identity", func(w http.ResponseWriter, r *http.Request) {
		identity, ok := s.PublicIdentity(r.Context())
		if !ok {
			http.Error(w, "identidade indisponível", http.StatusServiceUnavailable)
			return
		}
		respond.JSON(w, http.StatusOK, identity)
	})
	// auth_request do nginx: 204 passa, 403 recusa.
	mux.HandleFunc("GET /api/mesh/pairing/authorize", func(w http.ResponseWriter, r *http.Request) {
		if gate.Authorize(r.Context(), r) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.WriteHeader(http.StatusForbidden)
	})
}

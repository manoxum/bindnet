package pairing

import (
	"encoding/json"
	"net/http"
)

// registerPeerRoutes regista a API publica entre nos (assinada depois de ativo).
func registerPeerRoutes(mux *http.ServeMux, s *Service) {
	registerMobilePeerRoutes(mux, s)
	mux.HandleFunc("POST /api/mesh/pairing/inbox", func(w http.ResponseWriter, r *http.Request) {
		var m requestMessage
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&m); err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		identity, status, err := s.receiveRequest(r.Context(), requestSource(r), m)
		if err != nil {
			http.Error(w, err.Error(), status)
			return
		}
		writeJSON(w, status, identity)
	})
	mux.HandleFunc("POST /api/mesh/pairing/{id}/{action}", func(w http.ResponseWriter, r *http.Request) {
		body, err := readBody(w, r)
		if err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		id, action := r.PathValue("id"), r.PathValue("action")
		var status int
		switch action {
		case "accept":
			status, err = s.receiveAccept(r.Context(), r, id, body)
		case "decline", "cancel", "revoke":
			status, err = s.receiveEnd(r.Context(), r, id, action, body)
		default:
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), status)
			return
		}
		w.WriteHeader(status)
	})
	mux.HandleFunc("GET /api/mesh/pairing/{id}/status", func(w http.ResponseWriter, r *http.Request) {
		message, p, signed, status := s.status(r.Context(), r, r.PathValue("id"))
		if status != http.StatusOK {
			http.Error(w, "emparelhamento desconhecido", status)
			return
		}
		writeSignedStatus(w, r, message, p, signed)
	})
	// Aviso assinado do outro lado: algo mudou la, sincronizar ja.
	mux.HandleFunc("POST /api/mesh/pairing/{id}/changed", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(s.receiveChanged(r.Context(), r, r.PathValue("id")))
	})
	mux.HandleFunc("GET /api/mesh/pairing/identity", func(w http.ResponseWriter, r *http.Request) {
		identity, ok := s.publicIdentity(r.Context())
		if !ok {
			http.Error(w, "identidade indisponível", http.StatusServiceUnavailable)
			return
		}
		writeJSON(w, http.StatusOK, identity)
	})
	// auth_request do nginx: 204 passa, 403 recusa.
	mux.HandleFunc("GET /api/mesh/pairing/authorize", func(w http.ResponseWriter, r *http.Request) {
		if s.authorize(r.Context(), r) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.WriteHeader(http.StatusForbidden)
	})
}

package inbound

import (
	"encoding/json"
	"net/http"

	"bindnet/backend/internal/pairing/protocol"
	"bindnet/backend/internal/pairing/respond"
)

// registerInbox recebe o pedido e as respostas do outro lado.
func registerInbox(mux *http.ServeMux, s *Inbound) {
	mux.HandleFunc("POST /api/mesh/pairing/inbox", func(w http.ResponseWriter, r *http.Request) {
		var m protocol.RequestMessage
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&m); err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		identity, status, err := s.Request(r.Context(), protocol.RequestSource(r), m)
		if err != nil {
			http.Error(w, err.Error(), status)
			return
		}
		respond.JSON(w, status, identity)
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
			status, err = s.Accept(r.Context(), r, id, body)
		case "decline", "cancel", "revoke":
			status, err = s.End(r.Context(), r, id, action, body)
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
}

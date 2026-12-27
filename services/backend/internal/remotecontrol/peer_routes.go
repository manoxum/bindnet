package remotecontrol

import (
	"encoding/json"
	"io"
	"net/http"

	"bindnet/backend/internal/pairing"
)

// phoneView e o acordo visto pelo celular, que nao recebe ligacoes: pergunta.
type phoneView struct {
	State   string `json:"state"`
	GrantID string `json:"grantId"`
	Terms
	ExpiresAt int64 `json:"expiresAt"` // segundos; 0 = sem prazo
}

func registerPeer(mux *http.ServeMux, s *Service, pairings *pairing.Service) {
	mux.HandleFunc("POST /api/mesh/pairing/{id}/"+s.kind.peer, func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<10))
		if err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		p, err := pairings.SignedLive(r, r.PathValue("id"), body)
		if err != nil {
			http.Error(w, "pedido não autorizado", http.StatusUnauthorized)
			return
		}
		var m message
		if json.Unmarshal(body, &m) != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		given, err := s.receive(r.Context(), p, m)
		if err != nil {
			http.Error(w, err.Error(), statusOf(err))
			return
		}
		if given.Accepted {
			pairing.WriteSigned(w, r, p, given)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /api/mesh/pairing/{id}/"+s.kind.peer, func(w http.ResponseWriter, r *http.Request) {
		p, err := pairings.SignedMobile(r, r.PathValue("id"), nil)
		if err != nil {
			http.Error(w, "pedido não autorizado", http.StatusUnauthorized)
			return
		}
		e, err := s.find(r.Context(), p.ID)
		if err != nil {
			http.Error(w, err.Error(), statusOf(err))
			return
		}
		pairing.WriteSigned(w, r, p, phoneViewOf(e))
	})
}

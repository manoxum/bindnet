package remotecontrol

import (
	"encoding/json"
	"io"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/pairing"
)

func reply(w http.ResponseWriter, value any, err error) {
	if err != nil {
		http.Error(w, err.Error(), statusOf(err))
		return
	}
	body, err := json.Marshal(value)
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(body)
}

func decode(w http.ResponseWriter, r *http.Request, target any) bool {
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(target) != nil {
		http.Error(w, "corpo inválido", http.StatusBadRequest)
		return false
	}
	return true
}

// RegisterRoutes liga a API do painel e do programa de computador (sessao) e a
// do outro no (assinada).
func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, s *Service, pairings *pairing.Service, aud *audit.Client) {
	record := func(r *http.Request, event string, node Node) {
		user, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), event, user, map[string]any{"section": "remote-control", "id": node.ID, "mode": node.Mode, "enabled": node.Enabled})
	}
	mux.HandleFunc("GET /api/remote-control", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		nodes, err := s.Nodes(r.Context())
		reply(w, map[string]any{"nodes": nodes, "agent": s.Status()}, err)
	}))
	mux.HandleFunc("PUT /api/remote-control/nodes/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var layout Layout
		if !decode(w, r, &layout) {
			return
		}
		node, err := s.SetLayout(r.Context(), r.PathValue("id"), layout)
		if err == nil {
			record(r, "remote_control_layout", node)
		}
		reply(w, node, err)
	}))
	mux.HandleFunc("POST /api/remote-control/nodes/{id}/{action}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		id, action := r.PathValue("id"), r.PathValue("action")
		var body struct {
			Terms
			Password string `json:"password"`
		}
		if (action == "request" || action == "accept") && !decode(w, r, &body) {
			return
		}
		terms := body.Terms
		var node Node
		var err error
		switch action {
		case "request":
			node, err = s.Request(r.Context(), id, terms, body.Password)
		case "accept":
			node, err = s.Accept(r.Context(), id, terms)
		case "end":
			node, err = s.End(r.Context(), id)
		case "view":
			node, err = s.OpenView(r.Context(), id)
		default:
			http.NotFound(w, r)
			return
		}
		if err == nil {
			record(r, "remote_control_"+action, node)
		}
		reply(w, node, err)
	}))
	mux.HandleFunc("PUT /api/remote-control/nodes/{id}/password", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Password string `json:"password"`
			Screen   bool   `json:"screen"`
		}
		if !decode(w, r, &body) {
			return
		}
		node, err := s.SetPassword(r.Context(), r.PathValue("id"), body.Password, body.Screen)
		if err == nil {
			action := "remote_control_password_set"
			if body.Password == "" {
				action = "remote_control_password_removed"
			}
			record(r, action, node)
		}
		reply(w, node, err)
	}))
	registerAgent(mux, admin, s)
	registerPeer(mux, s, pairings)
}

func registerAgent(mux *http.ServeMux, admin *auth.Administrator, s *Service) {
	mux.HandleFunc("GET /api/remote-control/agent", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		body, err := s.WaitAgentNodes(r.Context(), r.URL.Query().Get("tag"))
		reply(w, json.RawMessage(body), err)
	}))
	mux.HandleFunc("PUT /api/remote-control/agent/status", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
		if err != nil || !json.Valid(body) {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		s.SetStatus(body)
		w.WriteHeader(http.StatusNoContent)
	}))
}

// phoneView e o acordo visto pelo celular, que nao recebe ligacoes: pergunta.
type phoneView struct {
	State   string `json:"state"`
	GrantID string `json:"grantId"`
	Terms
	ExpiresAt int64 `json:"expiresAt"` // segundos; 0 = sem prazo
}

func registerPeer(mux *http.ServeMux, s *Service, pairings *pairing.Service) {
	mux.HandleFunc("POST /api/mesh/pairing/{id}/control", func(w http.ResponseWriter, r *http.Request) {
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
	mux.HandleFunc("GET /api/mesh/pairing/{id}/control", func(w http.ResponseWriter, r *http.Request) {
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

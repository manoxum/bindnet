package forward

import (
	"encoding/json"
	"net/http"
)

// Handler expoe PUT /vpn/clients (estado desejado completo) e GET /vpn/clients.
// A autenticacao Bearer e feita antes, em broker.Service.
type Handler struct {
	manager *Manager
	last    []Result
}

func NewHandler(manager *Manager) *Handler { return &Handler{manager: manager} }

func reply(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.manager.mu.Lock()
		last := h.last
		h.manager.mu.Unlock()
		reply(w, http.StatusOK, map[string]any{"clients": last})
	case http.MethodPut:
		var body struct {
			Clients []Client `json:"clients"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			http.Error(w, "pedido invalido", http.StatusBadRequest)
			return
		}
		results, err := h.manager.Apply(r.Context(), body.Clients)
		if results == nil && err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		h.manager.mu.Lock()
		h.last = results
		h.manager.mu.Unlock()
		if err != nil {
			w.Header().Set("X-VPN-Egress-Error", "rules")
		}
		reply(w, http.StatusOK, map[string]any{"clients": results})
	default:
		http.Error(w, "metodo nao permitido", http.StatusMethodNotAllowed)
	}
}

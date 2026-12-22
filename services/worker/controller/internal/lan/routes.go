package lan

import (
	"encoding/json"
	"net/http"
)

// RegisterRoutes expoe as rotas especificas de rede local. Nenhuma recebe
// comando arbitrario: so le a tabela ARP ou envia um magic packet para um
// MAC validado.
func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /lan/neighbors", func(w http.ResponseWriter, _ *http.Request) {
		neighbors, err := ReadNeighbors()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, neighbors)
	})
	mux.HandleFunc("POST /lan/wake", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			MAC string `json:"mac"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
			http.Error(w, "pedido invalido", http.StatusBadRequest)
			return
		}
		sent, err := Wake(req.MAC)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]int{"sent": sent})
	})
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

// Package snx encaminha clientes e este computador para as redes internas da SNX.
package snx

import (
	"encoding/json"
	"net/http"
)

// snxRequest e o estado desejado COMPLETO da rede interna (SNX): as redes que o
// gateway anunciou e quem pode chegar la. O resto do trafego nao e tocado.
type snxRequest struct {
	Interface string   `json:"interface"` // so precisa de vir quando ha clientes
	Gateway   string   `json:"gateway"`
	Networks  []string `json:"networks"`
	Clients   []string `json:"clients"`
	Host      bool     `json:"host"`
}

// Conflict e uma rota deste computador que vence a rede interna.
type Conflict struct {
	Network string `json:"network"`
	Local   string `json:"local"`
	Device  string `json:"device"`
}

// RegisterRoutes expoe POST /vpn/snx/apply, sem comando nem filtro livre.
func RegisterRoutes(mux *http.ServeMux, resolveAP func(string) (string, error)) {
	mux.HandleFunc("POST /vpn/snx/apply", func(w http.ResponseWriter, r *http.Request) {
		var req snxRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		conflicts := []Conflict{}
		if len(req.Networks) == 0 || (!req.Host && len(req.Clients) == 0) {
			snxTeardown()
		} else {
			plan, err := buildSnxPlan(req)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if conflicts, err = snxApply(plan, req.Interface, resolveAP); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"conflicts": conflicts})
	})
}

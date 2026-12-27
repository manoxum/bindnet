// Package steer prende cada cliente do hotspot ao tunel OpenVPN da sua politica.
package steer

import (
	"encoding/json"
	"net/http"
)

// Client e um cliente do hotspot preso a um slot de tunel (Slot -1 = sem
// tunel: fica sem saida, nunca vai direto para a internet).
type Client struct {
	IP   string `json:"ip"`
	Slot int    `json:"slot"`
}

type applyRequest struct {
	Interface string   `json:"interface"`
	Enabled   bool     `json:"enabled"`
	Gateway   string   `json:"gateway"`
	DNS       string   `json:"dns"`
	Clients   []Client `json:"clients"`
}

// RegisterRoutes expoe POST /vpn/steer/apply, sem comando nem filtro livre.
func RegisterRoutes(mux *http.ServeMux, resolveAP func(string) (string, error)) {
	mux.HandleFunc("POST /vpn/steer/apply", func(w http.ResponseWriter, r *http.Request) {
		var req applyRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
			http.Error(w, "corpo invalido", http.StatusBadRequest)
			return
		}
		if !req.Enabled {
			teardown()
			w.WriteHeader(http.StatusNoContent)
			return
		}
		plan, err := buildPlan(req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if plan.APIface, err = resolveAP(req.Interface); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		if err := apply(plan); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

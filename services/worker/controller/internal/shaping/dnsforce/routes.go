package dnsforce

import (
	"encoding/json"
	"net/http"
	"strings"

	"bindnet/worker/internal/shaping/interfaces"
)

type dnsForceRequest struct {
	Interface string `json:"interface"`
	Enabled   bool   `json:"enabled"`
	Gateway   string `json:"gateway"`
}

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /hotspot/dnsforce/apply", handleDNSForceApply)
}

func handleDNSForceApply(w http.ResponseWriter, r *http.Request) {
	var req dnsForceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "corpo invalido", http.StatusBadRequest)
		return
	}
	if !req.Enabled {
		teardownDNSForce()
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if strings.TrimSpace(req.Interface) == "" || strings.TrimSpace(req.Gateway) == "" {
		http.Error(w, "campos 'interface' e 'gateway' obrigatorios", http.StatusBadRequest)
		return
	}
	apIface, _, err := interfaces.Resolve(req.Interface)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	if err := applyDNSForce(apIface, req.Gateway); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

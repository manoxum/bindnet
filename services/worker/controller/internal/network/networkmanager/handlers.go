package networkmanager

import (
	"encoding/json"
	"net/http"
)

type interfaceRequest struct {
	Interface string `json:"interface"`
}

// HandleWifiUnmanage e o endpoint HTTP fino sobre UnmanageWifiInterface
// - ver essa funcao para a logica real. Mantido para uso manual/futuro
// (ex.: painel), mas o fluxo critico (POST /hotspot/start) chama
// UnmanageWifiInterface direto, sem round-trip HTTP - ver internal/hotspot/service.go.
func HandleWifiUnmanage(w http.ResponseWriter, r *http.Request) {
	var req interfaceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Interface == "" {
		http.Error(w, "campo 'interface' obrigatorio", http.StatusBadRequest)
		return
	}
	if err := UnmanageWifiInterface(req.Interface); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleWifiManage remove o drop-in e devolve a interface ao controle
// normal do NetworkManager.
func HandleWifiManage(w http.ResponseWriter, r *http.Request) {
	var req interfaceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Interface == "" {
		http.Error(w, "campo 'interface' obrigatorio", http.StatusBadRequest)
		return
	}
	if err := ManageWifiInterface(req.Interface); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

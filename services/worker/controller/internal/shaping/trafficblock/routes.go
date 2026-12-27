// Package trafficblock para o trafego de um dispositivo sem o tirar do Wi-Fi.
package trafficblock

import (
	"encoding/json"
	"net/http"
	"strings"

	"bindnet/worker/internal/network"
	"bindnet/worker/internal/shaping/interfaces"
)

type hotspotTrafficBlockRequest struct {
	Interface string `json:"interface"`
	MAC       string `json:"mac"`
	IP        string `json:"ip,omitempty"`
}

// RegisterRoutes expoe o bloqueio de trafego por falta de
// credito - diferente de /hotspot/block (hostapd deny_acl+deauth, usado
// so pelo bloqueio manual do admin), aqui o dispositivo continua
// associado ao Wi-Fi, so o trafego para de passar (DROP via iptables).
func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /hotspot/trafficblock", handleTrafficBlock)
	mux.HandleFunc("POST /hotspot/trafficunblock", handleTrafficUnblock)
}

func handleTrafficBlock(w http.ResponseWriter, r *http.Request) {
	handleTrafficBlockAction(w, r, true)
}

func handleTrafficUnblock(w http.ResponseWriter, r *http.Request) {
	handleTrafficBlockAction(w, r, false)
}

func handleTrafficBlockAction(w http.ResponseWriter, r *http.Request, block bool) {
	var req hotspotTrafficBlockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "corpo invalido", http.StatusBadRequest)
		return
	}
	mac, err := network.NormalizeMAC(req.MAC)
	if err != nil {
		http.Error(w, "mac invalido", http.StatusBadRequest)
		return
	}
	req.Interface = strings.TrimSpace(req.Interface)
	if req.Interface == "" {
		http.Error(w, "campo 'interface' obrigatorio", http.StatusBadRequest)
		return
	}

	if !block {
		removeDeviceTrafficBlock(mac)
		w.WriteHeader(http.StatusNoContent)
		return
	}

	apIface, uplinkIface, err := interfaces.Resolve(req.Interface)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	if err := ensureDeviceTrafficBlock(apIface, uplinkIface, mac, strings.TrimSpace(req.IP)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

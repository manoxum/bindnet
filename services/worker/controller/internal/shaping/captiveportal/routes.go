package captiveportal

import (
	"encoding/json"
	"net/http"
	"strings"

	"bindnet/worker/internal/network"
	"bindnet/worker/internal/shaping/interfaces"
)

type hotspotCaptivePortalRequest struct {
	Interface string `json:"interface"`
	MAC       string `json:"mac"`
	PortalURL string `json:"portalUrl,omitempty"`
}

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /hotspot/captiveportal/enable", handleCaptivePortalEnable)
	mux.HandleFunc("POST /hotspot/captiveportal/disable", handleCaptivePortalDisable)
}

func handleCaptivePortalEnable(w http.ResponseWriter, r *http.Request) {
	var req hotspotCaptivePortalRequest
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
	req.PortalURL = strings.TrimSpace(req.PortalURL)
	if req.Interface == "" || req.PortalURL == "" {
		http.Error(w, "campos 'interface' e 'portalUrl' obrigatorios", http.StatusBadRequest)
		return
	}
	setCaptivePortalURL(req.PortalURL)

	apIface, _, err := interfaces.Resolve(req.Interface)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	if err := ensureDeviceCaptiveRedirect(apIface, mac); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func handleCaptivePortalDisable(w http.ResponseWriter, r *http.Request) {
	var req hotspotCaptivePortalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "corpo invalido", http.StatusBadRequest)
		return
	}
	mac, err := network.NormalizeMAC(req.MAC)
	if err != nil {
		http.Error(w, "mac invalido", http.StatusBadRequest)
		return
	}
	removeDeviceCaptiveRedirect(mac)
	w.WriteHeader(http.StatusNoContent)
}

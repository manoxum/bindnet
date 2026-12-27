package vpn

import (
	"bindnet/vpn-egress/internal/broker/respond"
	"bindnet/vpn-egress/internal/selection"
	"encoding/json"
	"net/http"
)

type RotationGate interface {
	RotateGeneration(selection.Policy, uint64, string) bool
}

func (h *Handler) rotate(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Policy       selection.Policy `json:"policy"`
		ExtensionKey string           `json:"extensionKey"`
		Generation   uint64           `json:"generation"`
		Reason       string           `json:"reason"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&input) != nil || input.ExtensionKey == "" || input.Generation == 0 {
		http.Error(w, "invalid VPN rotation request", 422)
		return
	}
	policy, err := h.policy(input.Policy)
	if err != nil {
		http.Error(w, "invalid or unavailable VPN policy", 422)
		return
	}
	switch input.Reason {
	case "origin blocked this VPN exit", "origin APIs unavailable on this VPN exit", "operator requested rotation":
	default:
		http.Error(w, "invalid VPN rotation reason", 422)
		return
	}
	gate, ok := h.gate.(RotationGate)
	if !ok {
		http.Error(w, "VPN rotation unavailable", 503)
		return
	}
	respond.JSON(w, 200, map[string]bool{"rotated": gate.RotateGeneration(policy, input.Generation, input.Reason)})
}

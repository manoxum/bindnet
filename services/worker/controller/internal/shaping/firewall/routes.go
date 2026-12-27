// Package firewall aplica as zonas wan e local do firewall do hotspot.
package firewall

import (
	"encoding/json"
	"net/http"
	"strings"

	"bindnet/worker/internal/shaping/interfaces"
)

// Zonas wan/local do firewall (cliente->internet e cliente->gateway),
// complementares a zona clients (BINDNET-ISOLATION). Diferente da zona
// clients, estas nao precisam de ap_isolate nem de reiniciar o hotspot:
// sao puro iptables no caminho forward/input, aplicadas ao vivo e
// reconstruidas so quando mudam. Ver wan.go e local.go
// para a mecanica de cada chain; aqui ficam a rota, a validacao e o
// utilitario de sincronizacao idempotente por assinatura de comentarios.
const (
	fwWanChain   = "BINDNET-FW-WAN"
	fwLocalChain = "BINDNET-FW-LOCAL"
)

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /hotspot/firewall/apply", handleFirewallApply)
}

type firewallZonePayload struct {
	MAC      string `json:"mac"`
	Protocol string `json:"protocol"`
	DstPorts string `json:"dstPorts"`
	DstHost  string `json:"dstHost"`
	Action   string `json:"action"`
}

type firewallApplyRequest struct {
	Interface   string                `json:"interface"`
	Enabled     bool                  `json:"enabled"`
	WanPolicy   string                `json:"wanPolicy"`
	WanRules    []firewallZonePayload `json:"wanRules"`
	LocalPolicy string                `json:"localPolicy"`
	LocalRules  []firewallZonePayload `json:"localRules"`
}

func handleFirewallApply(w http.ResponseWriter, r *http.Request) {
	var req firewallApplyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "corpo invalido", http.StatusBadRequest)
		return
	}
	if !req.Enabled {
		teardownFirewallZones()
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if strings.TrimSpace(req.Interface) == "" {
		http.Error(w, "campo 'interface' obrigatorio", http.StatusBadRequest)
		return
	}
	if !isValidPolicy(req.WanPolicy) || !isValidPolicy(req.LocalPolicy) {
		http.Error(w, "politica de zona invalida", http.StatusBadRequest)
		return
	}
	apIface, uplinkIface, err := interfaces.Resolve(req.Interface)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	wanRules, err := sanitizeZoneRules(req.WanRules, true)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	localRules, err := sanitizeZoneRules(req.LocalRules, false)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := syncWanChain(apIface, uplinkIface, req.WanPolicy, wanRules); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := syncLocalChain(apIface, req.LocalPolicy, localRules); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

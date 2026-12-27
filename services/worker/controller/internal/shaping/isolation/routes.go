// Package isolation aplica o isolamento entre clientes do hotspot (chain BINDNET-ISOLATION).
package isolation

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"

	"bindnet/worker/internal/network"
	"bindnet/worker/internal/shaping/interfaces"
	"bindnet/worker/internal/shaping/iptables"
)

// RegisterRoutes expoe o isolamento de clientes do hotspot: o
// backend manda o estado desejado COMPLETO (pares MAC origem -> IP
// destino que podem iniciar trafego) e o worker materializa isso no
// chain BINDNET-ISOLATION (ver entries.go e chain.go) - idempotente e sem
// estado local, mesma filosofia do shaping/bloqueio por credito.
func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /hotspot/isolation/apply", handleIsolationApply)
}

type isolationPairPayload struct {
	MAC      string `json:"mac"`
	IP       string `json:"ip"`
	Protocol string `json:"protocol"`
	DstPorts string `json:"dstPorts"`
	Action   string `json:"action"`
}

type isolationApplyRequest struct {
	Interface string                 `json:"interface"`
	Enabled   bool                   `json:"enabled"`
	Pairs     []isolationPairPayload `json:"pairs"`
}

func handleIsolationApply(w http.ResponseWriter, r *http.Request) {
	var req isolationApplyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "corpo invalido", http.StatusBadRequest)
		return
	}

	if !req.Enabled {
		teardownIsolation(strings.TrimSpace(req.Interface))
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if strings.TrimSpace(req.Interface) == "" {
		http.Error(w, "campo 'interface' obrigatorio", http.StatusBadRequest)
		return
	}
	apIface, _, err := interfaces.Resolve(req.Interface)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	pairs := make([]isolationPairPayload, 0, len(req.Pairs))
	for _, pair := range req.Pairs {
		mac, err := network.NormalizeMAC(pair.MAC)
		if err != nil {
			http.Error(w, "mac invalido: "+pair.MAC, http.StatusBadRequest)
			return
		}
		if net.ParseIP(pair.IP) == nil {
			http.Error(w, "ip invalido: "+pair.IP, http.StatusBadRequest)
			return
		}
		if !iptables.IsValidProtocol(pair.Protocol) {
			http.Error(w, "protocolo invalido: "+pair.Protocol, http.StatusBadRequest)
			return
		}
		if pair.DstPorts != "" && !iptables.IsValidPortList(pair.DstPorts) {
			http.Error(w, "portas invalidas: "+pair.DstPorts, http.StatusBadRequest)
			return
		}
		if pair.Action != "allow" && pair.Action != "deny" {
			http.Error(w, "acao invalida: "+pair.Action, http.StatusBadRequest)
			return
		}
		pairs = append(pairs, isolationPairPayload{
			MAC: mac, IP: pair.IP, Protocol: pair.Protocol, DstPorts: pair.DstPorts, Action: pair.Action,
		})
	}

	if err := ensureIsolationSysctls(apIface); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := syncIsolationChain(apIface, pairs); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

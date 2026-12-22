// Package vpnsteer encaminha clientes do hotspot (por IP de origem) para o
// contentor vpn-egress, que os leva ao tunel OpenVPN da politica de cada um.
// O backend manda o estado desejado COMPLETO; aqui tudo e idempotente e sem
// estado, no mesmo molde do isolamento (shaping/isolation.go). Nunca mexe na
// tabela de rotas principal: so regras de origem (ip rule) e tabelas proprias.
package vpnsteer

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/netip"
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

const maxClients = 1024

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
		if plan.apIface, err = resolveAP(req.Interface); err != nil {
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

type plan struct {
	apIface string
	bridge  string
	gateway netip.Addr
	dns     netip.Addr
	clients []Client
}

func privateIPv4(raw string) (netip.Addr, error) {
	ip, err := netip.ParseAddr(raw)
	if err != nil || !ip.Is4() || !ip.IsPrivate() {
		return netip.Addr{}, fmt.Errorf("IP invalido (so IPv4 privado): %q", raw)
	}
	return ip, nil
}

func buildPlan(req applyRequest) (plan, error) {
	if req.Interface == "" {
		return plan{}, fmt.Errorf("campo 'interface' obrigatorio")
	}
	gateway, err := privateIPv4(req.Gateway)
	if err != nil {
		return plan{}, fmt.Errorf("gateway: %w", err)
	}
	dns, err := netip.ParseAddr(req.DNS)
	if err != nil || !dns.Is4() || dns.IsPrivate() || dns.IsLoopback() || dns.IsUnspecified() {
		return plan{}, fmt.Errorf("dns: precisa de IPv4 publico: %q", req.DNS)
	}
	if len(req.Clients) > maxClients {
		return plan{}, fmt.Errorf("clientes a mais (maximo %d)", maxClients)
	}
	seen := map[string]bool{}
	clients := make([]Client, 0, len(req.Clients))
	for _, c := range req.Clients {
		ip, err := privateIPv4(c.IP)
		if err != nil {
			return plan{}, err
		}
		if c.Slot < -1 || c.Slot > 7 || seen[ip.String()] || ip == gateway {
			return plan{}, fmt.Errorf("cliente invalido: %s slot %d", c.IP, c.Slot)
		}
		seen[ip.String()] = true
		clients = append(clients, Client{IP: ip.String(), Slot: c.Slot})
	}
	return plan{gateway: gateway, dns: dns, clients: clients}, nil
}

package steer

import (
	"fmt"
	"net/netip"

	"bindnet/worker/internal/vpnsteer/hostnet"
)

type Plan struct {
	APIface string
	Bridge  string
	gateway netip.Addr
	DNS     netip.Addr
	clients []Client
}

func buildPlan(req applyRequest) (Plan, error) {
	if req.Interface == "" {
		return Plan{}, fmt.Errorf("campo 'interface' obrigatorio")
	}
	gateway, err := hostnet.PrivateIPv4(req.Gateway)
	if err != nil {
		return Plan{}, fmt.Errorf("gateway: %w", err)
	}
	dns, err := netip.ParseAddr(req.DNS)
	if err != nil || !dns.Is4() || dns.IsPrivate() || dns.IsLoopback() || dns.IsUnspecified() {
		return Plan{}, fmt.Errorf("dns: precisa de IPv4 publico: %q", req.DNS)
	}
	if len(req.Clients) > hostnet.MaxClients {
		return Plan{}, fmt.Errorf("clientes a mais (maximo %d)", hostnet.MaxClients)
	}
	seen := map[string]bool{}
	clients := make([]Client, 0, len(req.Clients))
	for _, c := range req.Clients {
		ip, err := hostnet.PrivateIPv4(c.IP)
		if err != nil {
			return Plan{}, err
		}
		if c.Slot < -1 || c.Slot > 7 || seen[ip.String()] || ip == gateway {
			return Plan{}, fmt.Errorf("cliente invalido: %s slot %d", c.IP, c.Slot)
		}
		seen[ip.String()] = true
		clients = append(clients, Client{IP: ip.String(), Slot: c.Slot})
	}
	return Plan{gateway: gateway, DNS: dns, clients: clients}, nil
}

package snx

import (
	"fmt"
	"net/netip"

	"bindnet/worker/internal/vpnsteer/hostnet"
)

type snxPlan struct {
	apIface  string
	bridge   string
	gateway  netip.Addr
	networks []netip.Prefix
	clients  []string
	host     bool
}

const (
	maxSnxNetworks = 512
	widestNetwork  = 8 // mais larga do que isto ja e "a internet toda"
)

func buildSnxPlan(req snxRequest) (snxPlan, error) {
	gateway, err := hostnet.PrivateIPv4(req.Gateway)
	if err != nil {
		return snxPlan{}, fmt.Errorf("gateway: %w", err)
	}
	if len(req.Networks) > maxSnxNetworks || len(req.Clients) > hostnet.MaxClients {
		return snxPlan{}, fmt.Errorf("redes ou clientes a mais (maximo %d e %d)", maxSnxNetworks, hostnet.MaxClients)
	}
	if len(req.Clients) > 0 && req.Interface == "" {
		return snxPlan{}, fmt.Errorf("campo 'interface' obrigatorio com clientes")
	}
	p := snxPlan{gateway: gateway, host: req.Host}
	for _, raw := range req.Networks {
		network, err := netip.ParsePrefix(raw)
		if err != nil || !network.Addr().Is4() || network.Bits() < widestNetwork || !network.Addr().IsGlobalUnicast() {
			return snxPlan{}, fmt.Errorf("rede invalida: %q", raw)
		}
		p.networks = append(p.networks, network.Masked())
	}
	seen := map[netip.Addr]bool{gateway: true}
	for _, raw := range req.Clients {
		ip, err := hostnet.PrivateIPv4(raw)
		if err != nil {
			return snxPlan{}, err
		}
		if seen[ip] {
			return snxPlan{}, fmt.Errorf("cliente invalido ou repetido: %s", raw)
		}
		seen[ip] = true
		p.clients = append(p.clients, ip.String())
	}
	return p, nil
}

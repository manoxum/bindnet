// Package forward encaminha clientes do hotspot (por IP de origem) para os
// tuneis OpenVPN do pool, no namespace deste contentor. Nunca altera a tabela
// de rotas principal; sem tunel verificado o cliente fica sem rota (prohibit).
package forward

import (
	"bindnet/vpn-egress/internal/selection"
	"fmt"
	"net/netip"
)

const MaxClients = 1024

// Client e um IP de origem e a politica VPN a que fica preso.
type Client struct {
	IP     string           `json:"ip"`
	Policy selection.Policy `json:"policy"`
}

// Result descreve onde cada cliente ficou; Slot -1 = sem tunel (bloqueado).
type Result struct {
	IP         string `json:"ip"`
	Slot       int    `json:"slot"`
	Ready      bool   `json:"ready"`
	ExitIP     string `json:"exitIp,omitempty"`
	Country    string `json:"country,omitempty"`
	Generation uint64 `json:"generation,omitempty"`
	Error      string `json:"error,omitempty"`
}

// Lease e o worker reservado para uma politica (ver gateway.Hold).
type Lease interface {
	Slot() int
	Alive() bool
	Status() map[string]any
	Release()
}

func parseClientIP(raw string) (netip.Addr, error) {
	ip, err := netip.ParseAddr(raw)
	if err != nil || !ip.Is4() || !ip.IsPrivate() {
		return netip.Addr{}, fmt.Errorf("IP de cliente invalido: %q", raw)
	}
	return ip, nil
}

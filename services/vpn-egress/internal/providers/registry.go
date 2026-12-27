// Package providers combines public relay catalogs; none grants target access.
package providers

import (
	"bindnet/vpn-egress/internal/providers/leap"
	"bindnet/vpn-egress/internal/providers/vpnbook"
	"bindnet/vpn-egress/internal/vpngate"
	"context"
)

type definition struct {
	id, name       string
	defaultEnabled bool
	run            func(context.Context) ([]vpngate.Server, error)
}

// O registo único liga nomes, preferências e descoberta. Novas fontes exigem
// ativação do operador: não alteram as políticas automáticas já existentes.
var definitions = []definition{
	{"vpngate", "VPN Gate", true, vpngate.Discover},
	{"vpnbook", "VPNBook", true, vpnbook.Discover},
	{"riseup", "RiseupVPN", false, leap.Riseup},
	{"coopvpn", "CoopVPN (beta)", false, leap.CoopVPN},
}

func Known(id string) bool {
	for _, source := range definitions {
		if source.id == id {
			return true
		}
	}
	return false
}

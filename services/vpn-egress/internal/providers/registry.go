package providers

import (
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
	{"vpnbook", "VPNBook", true, vpnbook},
	{"riseup", "RiseupVPN", false, riseup},
	{"coopvpn", "CoopVPN (beta)", false, coopvpn},
}

func Known(id string) bool {
	for _, source := range definitions {
		if source.id == id {
			return true
		}
	}
	return false
}

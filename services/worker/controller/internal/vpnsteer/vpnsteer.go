// Package vpnsteer encaminha clientes do hotspot (por IP de origem) para o
// contentor vpn-egress, que os leva ao tunel OpenVPN da politica de cada um
// (subpacote steer), e para as redes internas da SNX (subpacote snx).
// O backend manda o estado desejado COMPLETO; aqui tudo e idempotente e sem
// estado, no mesmo molde do isolamento (shaping/isolation). Nunca mexe na
// tabela de rotas principal: so regras de origem (ip rule) e tabelas proprias.
package vpnsteer

import (
	"net/http"

	"bindnet/worker/internal/vpnsteer/snx"
	"bindnet/worker/internal/vpnsteer/steer"
)

// RegisterRoutes expoe as rotas da VPN dos clientes e da rede interna;
// resolveAP traduz a WIFI_INTERFACE para a interface real do AP.
func RegisterRoutes(mux *http.ServeMux, resolveAP func(string) (string, error)) {
	steer.RegisterRoutes(mux, resolveAP)
	snx.RegisterRoutes(mux, resolveAP)
}

// Package shaping controla contagem/limite de banda por dispositivo e o
// bloqueio de trafego (por credito) e portal cativo do hotspot, via
// iptables (mangle/filter/nat) e tc (HTB). Resolve as interfaces AP/uplink
// reais do create_ap pelo pacote compose. Cada assunto tem o seu subpacote;
// este e so a fachada que o cmd/controller usa.
package shaping

import (
	"net/http"

	"bindnet/worker/internal/shaping/bandwidth"
	"bindnet/worker/internal/shaping/captiveportal"
	"bindnet/worker/internal/shaping/dnsforce"
	"bindnet/worker/internal/shaping/firewall"
	"bindnet/worker/internal/shaping/interfaces"
	"bindnet/worker/internal/shaping/isolation"
	"bindnet/worker/internal/shaping/trafficblock"
)

// RegisterRoutes expoe todas as rotas de controle de trafego do hotspot.
func RegisterRoutes(mux *http.ServeMux) {
	bandwidth.RegisterRoutes(mux)
	trafficblock.RegisterRoutes(mux)
	isolation.RegisterRoutes(mux)
	firewall.RegisterRoutes(mux)
	captiveportal.RegisterRoutes(mux)
	dnsforce.RegisterRoutes(mux)
}

// StartCaptivePortalResponder sobe o responder local do portal cativo.
func StartCaptivePortalResponder() { captiveportal.StartResponder() }

// ResolveAPInterface devolve a interface real do AP criada pelo create_ap
// para a WIFI_INTERFACE configurada.
func ResolveAPInterface(wifiIface string) (string, error) { return interfaces.ResolveAP(wifiIface) }

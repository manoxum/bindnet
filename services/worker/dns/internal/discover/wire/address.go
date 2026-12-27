package wire

import (
	"net"
	"net/url"
	"strings"
	"time"

	"bindnet/dns-provider/internal/core"
)

// Um peer e configurado como host:porta (canal direto na rede) ou como a URL
// do seu gateway Pangolin (https://bindnet.exemplo.com): pelo gateway, o
// endpoint de descoberta fica em /_bindnet/discover/* (site gerado pelo
// backend, ver services/backend/internal/meshtunnel/gateway_site.go).

// gatewayDiscoverPrefix e o caminho do endpoint de descoberta atras do gateway.
const gatewayDiscoverPrefix = "/_bindnet"

// URL monta a URL de um endpoint de descoberta do peer; fingerprint
// (quando informado) identifica este no para o split horizon do outro lado.
func URL(peer, path, fingerprint string) string {
	base := "http://" + peer
	if core.IsGatewayAddress(peer) {
		base = strings.TrimRight(strings.TrimSpace(peer), "/") + gatewayDiscoverPrefix
	}
	if fingerprint == "" {
		return base + path
	}
	return base + path + "?from=" + url.QueryEscape(fingerprint)
}

// Timeout da mais tempo a um gateway: o pedido atravessa a
// internet e o servidor Pangolin antes de chegar ao no.
func Timeout(peer string) time.Duration {
	if core.IsGatewayAddress(peer) {
		return 15 * time.Second
	}
	return 5 * time.Second
}

// HostOf extrai o IP de um endereco "host:porta"; devolve o valor original
// se nao tiver esse formato (ex.: a origem sintetica "self", que nunca
// deve bater com um IP de requisitante de verdade). A URL de um gateway
// (https://...) e um canal por si: fica inteira (SplitHostPort partiria
// "https://x" em "https" e "//x").
func HostOf(addr string) string {
	if core.IsGatewayAddress(addr) {
		return strings.TrimRight(strings.TrimSpace(addr), "/")
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return addr
	}
	return host
}

package pairing

import (
	"context"
	"net"
	"net/http"
	"strings"
	"time"
)

// O backend corre numa ponte Docker (10.91.0.x) e nao ve as interfaces do
// computador: os enderecos reais vem do worker (rede do host).

// HostInfo sao os IPv4 de rede deste computador e, se pedido, o IP de origem
// que ele usa para chegar a um destino.
type HostInfo struct {
	Addresses []string `json:"addresses"`
	Source    string   `json:"source"`
}

// HostLookup pergunta ao worker; to vazio so devolve os enderecos.
type HostLookup func(ctx context.Context, to string) (HostInfo, error)

var hostLookup HostLookup

// SetHost liga a consulta ao worker (ver cmd/backend).
func SetHost(lookup HostLookup) { hostLookup = lookup }

func lookupHost(ctx context.Context, to string) (HostInfo, bool) {
	if hostLookup == nil {
		return HostInfo{}, false
	}
	callCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	info, err := hostLookup(callCtx, to)
	return info, err == nil
}

// announcedChannels sao os canais que este no anuncia ao outro depois de
// aceite: os IPv4 do computador com a porta da descoberta; nenhum com a
// localizacao desligada.
func announcedChannels(ctx context.Context, me Identity) []string {
	if !me.Visible {
		return []string{}
	}
	info, ok := lookupHost(ctx, "")
	if !ok {
		return []string{}
	}
	channels := make([]string, 0, len(info.Addresses))
	for _, address := range info.Addresses {
		channels = append(channels, net.JoinHostPort(address, me.DiscoverPort))
	}
	return cleanChannels(channels)
}

// Cabecalho posto pelo nginx de borda (nunca pelo cliente) a dizer por onde
// entrou o pedido de emparelhamento.
const headerChannel = "X-Bindnet-Channel"

// RequestSource e o IP de quem fez o pedido, visto pelo nginx; vazio pelo gateway.
func RequestSource(r *http.Request) string { return requestSource(r) }

// requestSource devolve o IP do outro no: pelo canal direto e o ultimo
// X-Forwarded-For que o nginx acrescentou; pelo gateway nao ha IP util (e o
// do proxy); sem nginx (testes) e o endereco da ligacao.
func requestSource(r *http.Request) string {
	switch r.Header.Get(headerChannel) {
	case "gateway":
		return ""
	case "direct":
		forwarded := r.Header.Get("X-Forwarded-For")
		return strings.TrimSpace(forwarded[strings.LastIndex(forwarded, ",")+1:])
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	return host
}

package protocol

import (
	"context"
	"net"
	"net/http"
	"strings"

	"bindnet/backend/internal/pairing/netaddr"
)

// Identity e o que este no envia sobre si no pedido e na aceitacao.
type Identity struct {
	Fingerprint  string
	NodeName     string
	Gateway      string
	CA           string
	DiscoverPort string
	// Visible: localizacao ligada; desligada, os pedidos nao anunciam os
	// enderecos de rede deste no (o outro usa o endereco de onde o pedido veio).
	Visible bool
}

// announcedChannels sao os canais que este no anuncia ao outro depois de
// aceite: os IPv4 do computador com a porta da descoberta; nenhum com a
// localizacao desligada.
func AnnouncedChannels(ctx context.Context, me Identity) []string {
	if !me.Visible {
		return []string{}
	}
	info, ok := netaddr.LookupHost(ctx, "")
	if !ok {
		return []string{}
	}
	channels := make([]string, 0, len(info.Addresses))
	for _, address := range info.Addresses {
		channels = append(channels, net.JoinHostPort(address, me.DiscoverPort))
	}
	return netaddr.Clean(channels)
}

// Cabecalho posto pelo nginx de borda (nunca pelo cliente) a dizer por onde
// entrou o pedido de emparelhamento.
const headerChannel = "X-Bindnet-Channel"

// RequestSource e o IP de quem fez o pedido, visto pelo nginx; vazio pelo gateway.
// Devolve o IP do outro no: pelo canal direto e o ultimo
// X-Forwarded-For que o nginx acrescentou; pelo gateway nao ha IP util (e o
// do proxy); sem nginx (testes) e o endereco da ligacao.
func RequestSource(r *http.Request) string {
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

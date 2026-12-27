package netaddr

import (
	"context"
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

func LookupHost(ctx context.Context, to string) (HostInfo, bool) {
	if hostLookup == nil {
		return HostInfo{}, false
	}
	callCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	info, err := hostLookup(callCtx, to)
	return info, err == nil
}

package exposure

import (
	"bindnet/backend/internal/exposure/naming"
	"bindnet/backend/internal/exposure/registry"
	"bindnet/backend/internal/exposure/sites"
)

// Exposure e um servico local publicado na malha com outro nome.
type Exposure = registry.Exposure

// LocalTLDs le DNS_LOCAL_TLDS ja normalizado.
func LocalTLDs(raw string) []string { return naming.LocalTLDs(raw) }

// AuthorizeLocation e o bloco nginx que pergunta ao backend se o pedido pode
// passar (ver sites.AuthorizeLocation).
func AuthorizeLocation(hostVar string, viaGateway bool) string {
	return sites.AuthorizeLocation(hostVar, viaGateway)
}

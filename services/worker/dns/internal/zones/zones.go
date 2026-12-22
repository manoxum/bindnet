// Package zones decide como o dns-provider resolve cada nome: zona local
// (loopback persistente ou IP da view), proximo salto da malha, mesh
// desconhecido (NXDOMAIN) ou fora de qualquer zona (encaminhar).
package zones

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/miekg/dns"

	"bindnet/dns-provider/internal/cache"
	"bindnet/dns-provider/internal/core"
	"bindnet/dns-provider/internal/store"
)

type Kind int

const (
	None Kind = iota
	Local
	Remote      // dono e outro no da malha, rota conhecida -> proxy pro proximo salto
	MeshUnknown // dentro de DOMAINS, mas sem dono local nem rota -> NXDOMAIN
	// LocalWildcard: casou so pelo curinga de TLD local (ex.: qualquer
	// "*.local"), sem ser um host/zona/rota concreta conhecida. Views
	// host/container resolvem normal (loopback); a view do HOTSPOT devolve
	// NXDOMAIN - senao um cliente que reanexa o search-domain a um dominio
	// bloqueado ("xvideos.com" -> "xvideos.com.local") cairia no gateway/
	// painel em vez de falhar limpo. Ver dnsserver.
	LocalWildcard
	// Tunneled: dono e outro no da malha e ha tunel local ativo para a zona
	// (mesh_tunnels) -> responde com IP deste no (como um nome local) e o
	// nginx local reparte o pedido pelos canais do no remoto.
	Tunneled
)

// For decide como resolver um nome. Alem da zona/tipo, devolve os canais do
// proximo salto (por ordem de failover) quando kind == Remote - so nesse
// caso o valor e significativo.
func For(fqdn string, cfg *core.Config) (zone string, kind Kind, nextHops []string) {
	// Os quatro serviços desta instalação sempre pertencem ao nó local.
	switch strings.TrimSuffix(strings.ToLower(fqdn), ".") {
	case "bindnet.local.com", "admin.bindnet.local.com", "nginx.local.com", "minio.local.com":
		return fqdn, Local, nil
	}
	labels := dns.SplitDomainName(fqdn)
	if len(labels) == 0 {
		return fqdn, None, nil
	}

	name := strings.Join(labels, ".")
	if cfg.NginxHosts[name] {
		return name + ".", Local, nil
	}
	if zone, ok := SuffixZoneFor(labels, cfg.NginxZones); ok {
		return zone + ".", Local, nil
	}
	if zone, ok := SuffixZoneFor(labels, cfg.DomainZones); ok {
		if zone == name || IsConcreteOwnedDomainZone(zone) {
			return zone + ".", Local, nil
		}
	}
	if zone, route, ok := cfg.Routes.LookupSuffix(labels); ok {
		if route.Source == "self" {
			return zone + ".", Local, nil
		}
		if cfg.Tunneled(zone) {
			return zone + ".", Tunneled, route.Hops()
		}
		if hops := route.Hops(); len(hops) > 0 {
			return zone + ".", Remote, hops
		}
		return zone + ".", MeshUnknown, nil
	}
	// TLDs locais casam por sufixo em qualquer profundidade ("local",
	// "local.com", "a.b.local"), e um sufixo declarado explicitamente em
	// DNS_LOCAL_TLDS vence o fallback mesh-unknown de DOMAINS abaixo.
	if zone, ok := SuffixZoneFor(labels, cfg.TLDs); ok {
		return zone + ".", LocalWildcard, nil
	}
	if zone, ok := SuffixZoneFor(labels, cfg.DomainZones); ok {
		return zone + ".", MeshUnknown, nil
	}
	return labels[len(labels)-1] + ".", None, nil
}

func SuffixZoneFor(labels []string, domains map[string]bool) (string, bool) {
	for i := 0; i < len(labels); i++ {
		zone := strings.Join(labels[i:], ".")
		if domains[zone] {
			return zone, true
		}
	}
	return "", false
}

func IsConcreteOwnedDomainZone(zone string) bool {
	return strings.Contains(zone, ".")
}

// AnswerIPFor resolve o IP de resposta conforme a view: container/hotspot
// respondem com o IP do socket que recebeu a consulta; host usa loopback
// persistente por hostname.
func AnswerIPFor(cfg *core.Config, v core.View, kind Kind, name string, responseIP string) (net.IP, error) {
	// Um A record configurado pelo operador vence a resposta derivada da
	// view, inclusive para clientes do hotspot.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if ip, ok, err := store.ExplicitAddress(ctx, cfg.DB, strings.TrimSuffix(name, ".")); err != nil {
		return nil, err
	} else if ok {
		return configuredAddressFor(cfg, name, ip), nil
	}
	if ip := configuredAddressFor(cfg, name, nil); ip != nil {
		return ip, nil
	}

	switch v {
	case core.ViewContainer:
		ip := net.ParseIP(responseIP)
		if ip == nil {
			return nil, fmt.Errorf("gateway Docker invalido para resposta: %q", responseIP)
		}
		return ip, nil
	case core.ViewHotspot:
		ip := net.ParseIP(responseIP)
		if ip == nil {
			return nil, fmt.Errorf("gateway do hotspot invalido para resposta: %q", responseIP)
		}
		return ip, nil
	default:
		return loopbackIPFor(cfg, name)
	}
}

// configuredAddressFor aplica a ordem de precedencia dos IPs definidos
// pelo operador: uma zona DNS explicita vence o IP estatico do TLD; este
// por sua vez vence o split-horizon automatico. O sufixo mais especifico
// e escolhido quando houver TLDs sobrepostos.
func configuredAddressFor(cfg *core.Config, name string, explicit net.IP) net.IP {
	if explicit != nil && explicit.To4() != nil {
		return explicit.To4()
	}
	tld, ok := matchingTLD(cfg, name)
	if !ok {
		return nil
	}
	// A presenca do TLD, e nao somente a de um IP estatico, define a
	// fronteira de prioridade. Assim, um TLD especifico no modo
	// automatico impede que o IP estatico de um TLD pai seja aplicado.
	if ip := cfg.TLDAddresses[tld]; ip != nil && ip.To4() != nil {
		return ip.To4()
	}
	return nil
}

func matchingTLD(cfg *core.Config, name string) (string, bool) {
	labels := dns.SplitDomainName(name)
	for i := 0; i < len(labels); i++ {
		tld := strings.Join(labels[i:], ".")
		if cfg.TLDs[tld] {
			return tld, true
		}
	}
	return "", false
}

// HasConfiguredAddress informa se o nome recebeu um A record manual ou
// pertence a um TLD com IP estatico. E usado antes do filtro de wildcard
// da view hotspot: ambos sao intencoes explicitas do operador, nao uma
// expansao acidental do search-domain.
func HasConfiguredAddress(cfg *core.Config, name string) (bool, error) {
	if configuredAddressFor(cfg, name, nil) != nil {
		return true, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, ok, err := store.ExplicitAddress(ctx, cfg.DB, strings.TrimSuffix(name, "."))
	return ok, err
}

func loopbackIPFor(cfg *core.Config, name string) (net.IP, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if offset, ok := cache.Offset(ctx, cfg.Cache, name); ok {
		return offsetToLoopback(offset), nil
	}

	originTLD, _ := matchingTLD(cfg, name)
	offset, err := store.GetOrAllocateOffset(ctx, cfg.DB, name, originTLD)
	if err != nil {
		return nil, err
	}
	cache.StoreOffset(ctx, cfg.Cache, name, offset)
	return offsetToLoopback(offset), nil
}

// offsetToLoopback converte um offset (sequence do Postgres, comeca em 2)
// num IP dentro de 127.0.0.0/8 - os 24 bits menos significativos do offset
// viram os tres ultimos octetos do IP.
func offsetToLoopback(offset int64) net.IP {
	b := uint32(offset) & 0xFFFFFF
	return net.IPv4(127, byte(b>>16), byte(b>>8), byte(b))
}

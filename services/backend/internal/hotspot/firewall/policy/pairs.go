// Package policy compila as regras de comunicacao em regras de par e de zona, sem I/O.
//
// firewall/policy/pairs.go e o motor PURO da zona 'clients' do
// firewall: dado quem esta conectado, o perfil efetivo de cada MAC e as
// regras, compila as entradas de firewall (por par MAC origem -> IP
// destino, com protocolo/portas/acao) que o worker instala no chain
// BINDNET-ISOLATION. Sem banco/HTTP aqui de proposito - e o que permite
// testar as modalidades em firewall/policy/pairs_test.go sem rede.
//
// Semantica de firewall: para cada par ordenado, as regras aplicaveis
// sao ordenadas por especificidade de ponta (dispositivo > perfil >
// qualquer), depois por especificidade L4 (protocolo/portas concretos
// acima de 'any'), e por fim bloquear antes de permitir em empate. O
// worker instala nessa ordem (iptables casa a primeira) e um DROP final
// no chain garante o default deny.
package policy

import (
	"bindnet/backend/internal/hotspot/store/commstore"
	"bindnet/backend/internal/hotspot/store/profilestore"
)

// Client e o minimo que o motor precisa saber de um cliente
// conectado agora (subconjunto de connected.Client).
type Client struct {
	MAC string
	IP  string
}

// PairRule e uma entrada concreta do chain da zona clients: o
// MAC origem falando com o IP destino, opcionalmente restrita a um
// protocolo/portas, permitida ou bloqueada.
type PairRule struct {
	MAC      string `json:"mac"`
	IP       string `json:"ip"`
	Protocol string `json:"protocol"`
	DstPorts string `json:"dstPorts"`
	Action   string `json:"action"`
}

// CompilePairs compila o estado desejado completo do chain de
// isolamento para os clientes conectados agora: para cada par ordenado
// (X -> Y) cujo IP de Y ja e conhecido, as entradas de firewall na
// ordem em que o worker deve instala-las. Pares sem nenhuma regra de
// permitir aplicavel sao omitidos (o DROP final do chain cobre). MACs
// sem perfil conhecido caem no perfil Padrao (mesma semantica do
// COALESCE de profilestore.DeviceRefs).
func CompilePairs(clients []Client, profileOf map[string]string, internalAllow map[string]bool, rules []commstore.CommRule) []PairRule {
	effectiveProfiles := effectiveProfileMap(clients, profileOf)

	pairs := []PairRule{}
	for _, src := range clients {
		for _, dst := range clients {
			if src.MAC == dst.MAC || dst.IP == "" {
				continue
			}
			entries := applicableRulesForPair(src.MAC, dst.MAC, effectiveProfiles, internalAllow, rules)
			if !hasAllow(entries) {
				continue
			}
			for _, entry := range entries {
				pairs = append(pairs, PairRule{
					MAC:      src.MAC,
					IP:       dst.IP,
					Protocol: entry.protocol,
					DstPorts: entry.dstPorts,
					Action:   entry.action,
				})
			}
		}
	}
	return pairs
}

// effectiveProfileMap resolve o perfil efetivo de cada MAC conectado -
// MAC sem perfil conhecido cai no perfil Padrao (mesma semantica do
// COALESCE de profilestore.DeviceRefs). Compartilhado pelas zonas
// clients/wan/local.
func effectiveProfileMap(clients []Client, profileOf map[string]string) map[string]string {
	effective := make(map[string]string, len(clients))
	for _, client := range clients {
		if profileID, ok := profileOf[client.MAC]; ok && profileID != "" {
			effective[client.MAC] = profileID
		} else {
			effective[client.MAC] = profilestore.DefaultProfileID
		}
	}
	return effective
}

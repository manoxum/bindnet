// groups.go junta os enderecos de um mesmo servidor Bindnet encontrados
// na busca. O mesmo no pode responder em varios IPs (LAN, hotspot, outra
// placa); a identidade dele e o fingerprint persistente, nunca o IP nem o
// nome (dois nos diferentes podem ter o mesmo nome).
package peers

import (
	"sort"
)

// groupDiscoveredPeers devolve um item por servidor: os peers com o mesmo
// fingerprint viram um so, com todos os enderecos em Addresses e o primeiro
// (ordem estavel) em Address. Peers sem fingerprint ficam um por endereco.
// O proprio no (fingerprint local) e descartado: ele pode ser achado por um
// IP que a busca nao reconhece como local.
func groupDiscoveredPeers(peers []discoveredPeer, localFingerprint string) []discoveredPeer {
	groups := map[string]*discoveredPeer{}
	var order []string
	for _, peer := range peers {
		if peer.Address == "" {
			continue
		}
		if localFingerprint != "" && peer.Fingerprint == localFingerprint {
			continue
		}
		if !compatibleVersion(localVersion(), localMinCompatible(), peer.Version, peer.MinCompatible) {
			continue
		}
		key := "address:" + peer.Address
		if peer.Fingerprint != "" {
			key = "fingerprint:" + peer.Fingerprint
		}
		group, ok := groups[key]
		if !ok {
			copied := peer
			copied.Addresses = nil
			copied.Domains = nil
			group = &copied
			groups[key] = group
			order = append(order, key)
		}
		mergeDiscoveredPeer(group, peer)
	}

	result := make([]discoveredPeer, 0, len(order))
	for _, key := range order {
		group := groups[key]
		sort.Strings(group.Addresses)
		group.Address = group.Addresses[0]
		group.Domains = normalizeDomains(group.Domains)
		result = append(result, *group)
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].NodeName != result[j].NodeName {
			return result[i].NodeName < result[j].NodeName
		}
		return result[i].Address < result[j].Address
	})
	return result
}

func mergeDiscoveredPeer(group *discoveredPeer, peer discoveredPeer) {
	if !containsString(group.Addresses, peer.Address) {
		group.Addresses = append(group.Addresses, peer.Address)
	}
	group.Domains = append(group.Domains, peer.Domains...)
	if group.Gateway == "" {
		group.Gateway = peer.Gateway
	}
	if (group.NodeName == "" || group.NodeName == group.Address) && peer.NodeName != "" && peer.NodeName != peer.Address {
		group.NodeName = peer.NodeName
	}
	if peer.LastSeenAt > group.LastSeenAt {
		group.LastSeenAt = peer.LastSeenAt
	}
}

func containsString(values []string, value string) bool {
	for _, item := range values {
		if item == value {
			return true
		}
	}
	return false
}

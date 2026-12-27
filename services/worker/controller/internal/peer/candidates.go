package peer

import (
	"log"
	"net"
	"sort"
	"strings"

	"bindnet/worker/internal/network"
)

const peerScanMaxCandidates = 768

// isVirtualScanInterface filtra interfaces que nunca fazem sentido varrer
// em busca de peers: "lo" e as geradas por Docker/VPN/bridge/uplink dummy
// Bindnet. Ao contrario de isVirtualInterface (internal/network), NAO exclui
// "ap0" - a interface AP virtual do hotspot e exatamente onde clientes do
// proprio hotspot (candidatos legitimos a peer) estao; excluir "ap0" aqui
// criaria um ponto cego que isVirtualInterface nao tem motivo pra ter,
// ja que seu proposito e outro (seletor de interface do painel).
func isVirtualScanInterface(name string) bool {
	if name == "lo" {
		return true
	}
	for _, prefix := range network.VirtualInterfacePrefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func peerScanCandidates() ([]string, map[string]bool, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, nil, err
	}

	localIPs := map[string]bool{}
	seen := map[string]bool{}
	var candidates []string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 {
			log.Printf("[worker] busca de peers: pulando interface %s (down)", iface.Name)
			continue
		}
		if isVirtualScanInterface(iface.Name) {
			log.Printf("[worker] busca de peers: pulando interface %s (virtual)", iface.Name)
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		before := len(candidates)
		for _, addr := range addrs {
			ip, network, ok := ipv4NetworkFromAddr(addr)
			if !ok {
				continue
			}
			localIPs[ip.String()] = true
			hosts := boundedIPv4Hosts(ip, network)
			if len(hosts) == 0 {
				log.Printf("[worker] busca de peers: interface %s (%s) nao gerou candidatos - mascara de rede degenerada (ex.: /32)? verifique a configuracao de rede", iface.Name, ip.String())
			}
			for _, candidate := range hosts {
				if seen[candidate] {
					continue
				}
				seen[candidate] = true
				candidates = append(candidates, candidate)
				if len(candidates) >= peerScanMaxCandidates {
					break
				}
			}
		}
		log.Printf("[worker] busca de peers: interface %s contribuiu %d candidato(s)", iface.Name, len(candidates)-before)
	}
	sort.Strings(candidates)
	return candidates, localIPs, nil
}

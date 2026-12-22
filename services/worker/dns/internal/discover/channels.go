package discover

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"sync"
	"time"
)

// Um peer da malha pode ter varios canais (IPs: LAN, hotspot, outra placa).
// O operador pode configurar mais de um endereco do mesmo servidor; o no
// local agrupa-os pelo fingerprint do peer e escolhe, a cada ciclo, por qual
// canal aprende as rotas e encaminha as consultas (NextHop). Assim e este no
// que decide qual IP do vizinho usar ao resolver, por exemplo,
// app1.ahmed.bnet - e troca de canal sozinho quando o atual deixa de
// responder.

// channelProbe e o resultado de consultar um endereco configurado.
type channelProbe struct {
	Address     string
	Fingerprint string
	NodeName    string
	Routes      []advertisedRoute
	Latency     time.Duration
	Err         error
}

// selectedChannels guarda o canal escolhido por peer (chave do grupo) entre
// ciclos, para nao trocar de IP a toa. So a goroutine de poll o usa.
var selectedChannels = map[string]string{}

// probeChannels consulta todos os enderecos em paralelo: info (identidade)
// e rotas de cada um.
func probeChannels(addresses []string) []channelProbe {
	probes := make([]channelProbe, len(addresses))
	var wg sync.WaitGroup
	for i, address := range addresses {
		wg.Add(1)
		go func(i int, address string) {
			defer wg.Done()
			probes[i] = probeChannel(address)
		}(i, address)
	}
	wg.Wait()
	return probes
}

func probeChannel(address string) channelProbe {
	started := time.Now()
	probe := channelProbe{Address: address}
	info, err := fetchInfo(address)
	if err != nil {
		probe.Err = err
		return probe
	}
	routes, err := fetchRoutes(address)
	if err != nil {
		probe.Err = err
		return probe
	}
	probe.Fingerprint = info.Fingerprint
	probe.NodeName = info.NodeName
	probe.Routes = routes
	probe.Latency = time.Since(started)
	return probe
}

// channelKey identifica o servidor por tras de um endereco: o fingerprint
// quando conhecido; sem ele, o proprio endereco (canal unico).
func channelKey(probe channelProbe) string {
	if probe.Fingerprint != "" {
		return "fingerprint:" + probe.Fingerprint
	}
	return "address:" + probe.Address
}

// chooseChannels devolve, por servidor, o probe escolhido entre os que
// responderam: mantem o canal anterior se ele ainda responde; senao, o de
// menor latencia (empate: menor endereco). previous e atualizado.
func chooseChannels(probes []channelProbe, previous map[string]string) []channelProbe {
	groups := map[string][]channelProbe{}
	var keys []string
	for _, probe := range probes {
		if probe.Err != nil {
			continue
		}
		key := channelKey(probe)
		if _, ok := groups[key]; !ok {
			keys = append(keys, key)
		}
		groups[key] = append(groups[key], probe)
	}
	sort.Strings(keys)

	chosen := make([]channelProbe, 0, len(keys))
	for _, key := range keys {
		candidates := groups[key]
		sort.Slice(candidates, func(i, j int) bool {
			if candidates[i].Latency != candidates[j].Latency {
				return candidates[i].Latency < candidates[j].Latency
			}
			return candidates[i].Address < candidates[j].Address
		})
		pick := candidates[0]
		for _, candidate := range candidates {
			if candidate.Address == previous[key] {
				pick = candidate
				break
			}
		}
		if old := previous[key]; old != "" && old != pick.Address {
			log.Printf("[dns-provider] canal do peer %s mudou de %s para %s", pick.NodeName, old, pick.Address)
		} else if old == "" && len(candidates) > 1 {
			log.Printf("[dns-provider] peer %s tem %d canais; usando %s", pick.NodeName, len(candidates), pick.Address)
		}
		previous[key] = pick.Address
		chosen = append(chosen, pick)
	}
	return chosen
}

// fetchInfo consulta a identidade (nome + fingerprint) de um peer.
func fetchInfo(peer string) (discoverInfo, error) {
	client := http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(fmt.Sprintf("http://%s/discover/info", peer))
	if err != nil {
		return discoverInfo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return discoverInfo{}, fmt.Errorf("status %d", resp.StatusCode)
	}
	var info discoverInfo
	err = json.NewDecoder(resp.Body).Decode(&info)
	return info, err
}

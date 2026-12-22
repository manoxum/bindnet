package discover

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"sync"
	"time"

	"bindnet/dns-provider/internal/core"
)

// Um peer da malha pode ter varios canais (IPs: LAN, hotspot, outra placa).
// Todos os enderecos configurados do mesmo servidor (mesmo fingerprint) sao
// registados como canais: a cada ciclo o no local escolhe o principal (por
// onde aprende as rotas) e guarda na rota todos os canais por ordem
// (NextHops). Ao resolver, por exemplo, app1.ahmed.bnet, o DNS tenta-os por
// essa ordem e passa ao seguinte quando um nao responde (ver
// dnsserver/meshforward.go).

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
func probeChannels(addresses []string, pairings map[string]core.Pairing) []channelProbe {
	probes := make([]channelProbe, len(addresses))
	var wg sync.WaitGroup
	for i, address := range addresses {
		wg.Add(1)
		go func(i int, address string) {
			defer wg.Done()
			probes[i] = probeChannel(address, pairings[address])
		}(i, address)
	}
	wg.Wait()
	return probes
}

func probeChannel(address string, p core.Pairing) channelProbe {
	started := time.Now()
	probe := channelProbe{Address: address}
	info, err := fetchInfo(address)
	if err != nil {
		probe.Err = err
		return probe
	}
	if info.Fingerprint != p.PeerFingerprint {
		probe.Err = fmt.Errorf("o Bindnet em %s não é o do emparelhamento (fingerprint %s)", address, info.Fingerprint)
		return probe
	}
	routes, err := fetchRoutes(address, p)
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

// channelChoice e o canal principal de um servidor e todos os seus canais
// por ordem de failover (principal, depois os que responderam por
// latencia, depois os que falharam mas ja se sabe que sao desse servidor).
type channelChoice struct {
	channelProbe
	Hops []string
}

// knownFingerprints lembra o fingerprint de cada endereco entre ciclos,
// para um canal que deixou de responder continuar no grupo do seu servidor.
var knownFingerprints = map[string]string{}

// chooseChannels devolve um channelChoice por servidor que respondeu por
// algum canal: mantem o principal anterior se ainda responde; senao, o de
// menor latencia (empate: menor endereco). previous e known sao atualizados.
func chooseChannels(probes []channelProbe, previous, known map[string]string) []channelChoice {
	healthy := map[string][]channelProbe{}
	failed := map[string][]string{}
	for _, probe := range probes {
		if probe.Err != nil {
			if fingerprint := known[probe.Address]; fingerprint != "" {
				key := "fingerprint:" + fingerprint
				failed[key] = append(failed[key], probe.Address)
			}
			continue
		}
		if probe.Fingerprint != "" {
			known[probe.Address] = probe.Fingerprint
		}
		key := channelKey(probe)
		healthy[key] = append(healthy[key], probe)
	}
	keys := make([]string, 0, len(healthy))
	for key := range healthy {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	choices := make([]channelChoice, 0, len(keys))
	for _, key := range keys {
		candidates := healthy[key]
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
			log.Printf("[dns-provider] canal principal do peer %s mudou de %s para %s", pick.NodeName, old, pick.Address)
		}
		previous[key] = pick.Address

		hops := []string{hostOf(pick.Address)}
		for _, candidate := range candidates {
			if candidate.Address != pick.Address {
				hops = append(hops, hostOf(candidate.Address))
			}
		}
		sort.Strings(failed[key])
		for _, address := range failed[key] {
			hops = append(hops, hostOf(address))
		}
		choices = append(choices, channelChoice{channelProbe: pick, Hops: uniqueHops(hops)})
	}
	return choices
}

func uniqueHops(hops []string) []string {
	seen := map[string]bool{}
	result := make([]string, 0, len(hops))
	for _, hop := range hops {
		if hop != "" && !seen[hop] {
			seen[hop] = true
			result = append(result, hop)
		}
	}
	return result
}

// fetchInfo consulta a identidade (nome + fingerprint) de um peer.
func fetchInfo(peer string) (discoverInfo, error) {
	client := http.Client{Timeout: discoverTimeout(peer)}
	resp, err := client.Get(discoverURL(peer, "/discover/info", ""))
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

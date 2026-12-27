package channels

import (
	"log"
	"sort"

	"bindnet/dns-provider/internal/discover/wire"
)

// Selected guarda o canal escolhido por peer (chave do grupo) entre
// ciclos, para nao trocar de IP a toa. So a goroutine de poll o usa.
var Selected = map[string]string{}

// channelKey identifica o servidor por tras de um endereco: o fingerprint
// quando conhecido; sem ele, o proprio endereco (canal unico).
func channelKey(probe Probe) string {
	if probe.Fingerprint != "" {
		return "fingerprint:" + probe.Fingerprint
	}
	return "address:" + probe.Address
}

// Choice e o canal principal de um servidor e todos os seus canais
// por ordem de failover (principal, depois os que responderam por
// latencia, depois os que falharam mas ja se sabe que sao desse servidor).
type Choice struct {
	Probe
	Hops []string
}

// KnownFingerprints lembra o fingerprint de cada endereco entre ciclos,
// para um canal que deixou de responder continuar no grupo do seu servidor.
var KnownFingerprints = map[string]string{}

// Choose devolve um Choice por servidor que respondeu por
// algum canal: mantem o principal anterior se ainda responde; senao, o de
// menor latencia (empate: menor endereco). previous e known sao atualizados.
func Choose(probes []Probe, previous, known map[string]string) []Choice {
	healthy := map[string][]Probe{}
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

	choices := make([]Choice, 0, len(keys))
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

		hops := []string{wire.HostOf(pick.Address)}
		for _, candidate := range candidates {
			if candidate.Address != pick.Address {
				hops = append(hops, wire.HostOf(candidate.Address))
			}
		}
		sort.Strings(failed[key])
		for _, address := range failed[key] {
			hops = append(hops, wire.HostOf(address))
		}
		choices = append(choices, Choice{Probe: pick, Hops: uniqueHops(hops)})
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

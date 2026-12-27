// Package channels consulta os enderecos de cada vizinho e escolhe o canal principal.
package channels

import (
	"fmt"
	"sync"
	"time"

	"bindnet/dns-provider/internal/core"
	"bindnet/dns-provider/internal/discover/wire"
)

// Um peer da malha pode ter varios canais (IPs: LAN, hotspot, outra placa).
// Todos os enderecos configurados do mesmo servidor (mesmo fingerprint) sao
// registados como canais: a cada ciclo o no local escolhe o principal (por
// onde aprende as rotas) e guarda na rota todos os canais por ordem
// (NextHops). Ao resolver, por exemplo, app1.ahmed.bnet, o DNS tenta-os por
// essa ordem e passa ao seguinte quando um nao responde (ver
// dnsserver/meshforward.go).

// Probe e o resultado de consultar um endereco configurado.
type Probe struct {
	Address     string
	Fingerprint string
	NodeName    string
	Routes      []wire.AdvertisedRoute
	Latency     time.Duration
	Err         error
}

// ProbeAll consulta todos os enderecos em paralelo: info (identidade)
// e rotas de cada um.
func ProbeAll(addresses []string, pairings map[string]core.Pairing) []Probe {
	probes := make([]Probe, len(addresses))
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

func probeChannel(address string, p core.Pairing) Probe {
	started := time.Now()
	probe := Probe{Address: address}
	info, err := wire.FetchInfo(address)
	if err != nil {
		probe.Err = err
		return probe
	}
	if info.Fingerprint != p.PeerFingerprint {
		probe.Err = fmt.Errorf("o Bindnet em %s não é o do emparelhamento (fingerprint %s)", address, info.Fingerprint)
		return probe
	}
	routes, err := wire.FetchRoutes(address, p)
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

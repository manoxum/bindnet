package peer

import (
	"context"
	"log"
	"sort"
	"sync"
	"time"
)

const (
	defaultPeerScanPort       = "8531"
	peerScanRequestTimeout    = 700 * time.Millisecond
	peerScanOverallTimeout    = 8 * time.Second
	peerScanConcurrentWorkers = 64
)

func scanLocalBindnetPeers(parent context.Context, port string) ([]peerScanResult, error) {
	candidates, localIPs, err := peerScanCandidates()
	if err != nil {
		return nil, err
	}
	if len(candidates) == 0 {
		log.Printf("[worker] busca de peers: nenhum candidato gerado, nada a testar na porta %s", port)
		return []peerScanResult{}, nil
	}
	started := time.Now()
	log.Printf("[worker] busca de peers: iniciando varredura de %d candidato(s) na porta %s", len(candidates), port)

	ctx, cancel := context.WithTimeout(parent, peerScanOverallTimeout)
	defer cancel()

	jobs := make(chan string)
	results := make(chan peerScanResult)
	var wg sync.WaitGroup
	for i := 0; i < peerScanConcurrentWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ip := range jobs {
				if localIPs[ip] {
					continue
				}
				if result, ok := probeBindnetPeer(ctx, ip, port); ok {
					results <- result
				}
			}
		}()
	}

	go func() {
		defer close(jobs)
		for _, ip := range candidates {
			select {
			case <-ctx.Done():
				return
			case jobs <- ip:
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	byAddress := map[string]peerScanResult{}
	for result := range results {
		byAddress[result.Address] = result
	}

	peers := make([]peerScanResult, 0, len(byAddress))
	for _, result := range byAddress {
		peers = append(peers, result)
	}
	sort.Slice(peers, func(i, j int) bool { return peers[i].Address < peers[j].Address })
	log.Printf("[worker] busca de peers: concluida em %s - %d candidato(s) testado(s), %d encontrado(s)", time.Since(started).Round(time.Millisecond), len(candidates), len(peers))
	return peers, nil
}

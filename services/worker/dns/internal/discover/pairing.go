package discover

import (
	"context"
	"log"
	"net/http"
	"time"

	"bindnet/dns-provider/internal/core"
	"bindnet/dns-provider/internal/store/mesh"
)

// A descoberta so corre entre Bindnets emparelhados (mesh_pairings, escrita
// pelo backend): este no consulta os que lhe oferecem servicos, assina cada
// pedido com a chave do emparelhamento e so aceita as rotas oferecidas.

// pairedPeers devolve os canais dos emparelhamentos ativos em que o outro
// no oferece servicos a este, e o emparelhamento de cada canal.
func pairedPeers(cfg *core.Config) ([]string, map[string]core.Pairing) {
	byAddress := map[string]core.Pairing{}
	if cfg.DB == nil {
		return nil, byAddress
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pairings, err := mesh.LoadPairings(ctx, cfg.DB)
	if err != nil {
		log.Printf("[dns-provider] aviso: falha ao carregar os emparelhamentos: %v", err)
		return nil, byAddress
	}
	var addresses []string
	for _, p := range pairings {
		if !p.PeerOfferEnabled {
			continue
		}
		for _, channel := range p.Channels {
			if _, seen := byAddress[channel]; seen || channel == "" {
				continue
			}
			byAddress[channel] = p
			addresses = append(addresses, channel)
		}
	}
	return addresses, byAddress
}

// requestPairing identifica o emparelhamento de um pedido recebido pela
// assinatura (o IP nao conta: pelo gateway e sempre o do proxy).
func requestPairing(cfg *core.Config, r *http.Request) (core.Pairing, bool) {
	id := r.Header.Get(core.HeaderPairingID)
	if id == "" || cfg.DB == nil {
		return core.Pairing{}, false
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	pairings, err := mesh.LoadPairings(ctx, cfg.DB)
	if err != nil {
		return core.Pairing{}, false
	}
	for _, p := range pairings {
		if p.ID != id {
			continue
		}
		err := core.VerifyRequest(p.SharedKey, r.Method, r.URL.Path, r.Header.Get(core.HeaderTimestamp), r.Header.Get(core.HeaderSignature), nil, time.Now())
		return p, err == nil
	}
	return core.Pairing{}, false
}

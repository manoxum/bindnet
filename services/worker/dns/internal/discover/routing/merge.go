// Package routing calcula as rotas proprias e oferecidas e aplica as dos vizinhos.
package routing

import (
	"time"

	"bindnet/dns-provider/internal/core"
	"bindnet/dns-provider/internal/discover/wire"
)

const (
	maxHops    = 16
	staleAfter = 45 * time.Second
)

// Merge aplica as rotas anunciadas por um peer no mapa "updated"
// (regra de vetor de distancia: distancia+1, nunca aprender uma rota de
// volta pro proprio dono, limite de saltos, so substitui uma rota
// existente vinda de outro peer se a nova distancia for menor).
func Merge(cfg *core.Config, updated map[string]core.Route, peer, via string, advertised []wire.AdvertisedRoute, hops []string) {
	for _, adv := range advertised {
		if adv.OwnerFingerprint != "" && adv.OwnerFingerprint == cfg.Fingerprint {
			continue // nunca aprender uma rota de volta para a propria identidade persistente
		}
		if adv.Owner == cfg.NodeName {
			continue // nunca aprender uma rota de volta para si mesmo
		}
		if cfg.RemoteMode == "manual" && adv.Distance > 0 {
			continue // vizinhos remotos so entram quando adicionados manualmente pelo painel
		}
		newDistance := adv.Distance + 1
		if newDistance > maxHops {
			continue
		}
		if _, ok := Own(cfg)[adv.Domain]; ok {
			continue // dominio anunciado localmente sempre vence
		}
		existing, exists := updated[adv.Domain]
		if exists && existing.Source != peer && newDistance >= existing.Distance {
			continue
		}
		updated[adv.Domain] = core.Route{
			Domain:           adv.Domain,
			Owner:            adv.Owner,
			OwnerFingerprint: adv.OwnerFingerprint,
			NextHop:          wire.HostOf(peer),
			NextHops:         hops,
			OwnerGateway:     cfg.AcceptGateway(adv.OwnerGateway),
			ViaFingerprint:   via,
			Distance:         newDistance,
			Source:           peer,
			State:            core.StateOK,
			LastSeen:         time.Now(),
		}
	}
}

// MarkStaleOrCarryOver preserva, no mapa "updated", qualquer rota
// aprendida antes que nao foi reconfirmada neste ciclo - marcando como
// "stale" (nunca apagando) se ja passou tempo demais sem confirmacao.
func MarkStaleOrCarryOver(previous, updated map[string]core.Route, activePeers []string) {
	activeSources := map[string]bool{}
	for _, peer := range activePeers {
		activeSources[peer] = true
	}
	for domain, old := range previous {
		if _, present := updated[domain]; present {
			continue
		}
		if old.Source == "self" {
			continue
		}
		if !activeSources[old.Source] {
			continue
		}
		if time.Since(old.LastSeen) > staleAfter {
			old.State = core.StateStale
		}
		updated[domain] = old
	}
}

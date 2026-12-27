package routing

import (
	"sort"

	"bindnet/dns-provider/internal/core"
	"bindnet/dns-provider/internal/discover/wire"
)

// Offered monta a resposta para um Bindnet emparelhado: so as rotas
// proprias que este no lhe oferece (nada se nao oferece). Rotas aprendidas
// de outros nos nunca sao repassadas: cada emparelhamento e so entre os
// dois nos, e o outro no nao pode chegar a um terceiro atraves deste.
func Offered(cfg *core.Config, p core.Pairing) []wire.AdvertisedRoute {
	result := []wire.AdvertisedRoute{}
	if !p.OfferEnabled {
		return result
	}
	for _, route := range Own(cfg) {
		if !core.CoveredBy(route.Domain, p.OfferServices) {
			continue
		}
		result = append(result, wire.AdvertisedRoute{
			Domain:           route.Domain,
			Owner:            route.Owner,
			OwnerFingerprint: route.OwnerFingerprint,
			OwnerGateway:     route.OwnerGateway,
			Distance:         route.Distance,
		})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Domain < result[j].Domain })
	return result
}

// OfferedByPeer filtra as rotas anunciadas pelo outro no: so as do proprio
// dono (distancia 0, mesmo fingerprint) e dentro do que ele oferece.
func OfferedByPeer(p core.Pairing, advertised []wire.AdvertisedRoute) []wire.AdvertisedRoute {
	var accepted []wire.AdvertisedRoute
	for _, route := range advertised {
		if route.Distance != 0 || route.OwnerFingerprint != p.PeerFingerprint || !core.CoveredBy(route.Domain, p.PeerOfferServices) {
			continue
		}
		accepted = append(accepted, route)
	}
	return accepted
}

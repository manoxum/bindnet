package reconcile

import (
	"context"
	"errors"
	"strings"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/netaddr"
	"bindnet/backend/internal/pairing/protocol"
	"bindnet/backend/internal/pairing/store"
)

// remoteEnd traduz o estado do outro lado num fim local (ou "").
var remoteEnd = map[string]map[string]string{
	model.StatePendingOut: {model.StateDeclinedLocal: model.StateDeclinedRemote, model.StateCancelledRemote: model.StateCancelledLocal},
	model.StatePendingIn:  {model.StateCancelledLocal: model.StateCancelledRemote, model.StateDeclinedRemote: model.StateDeclinedLocal},
	model.StateActive:     {model.StateRevokedLocal: model.StateRevokedRemote, model.StateRevokedRemote: model.StateRevokedRemote},
}

func (s *Reconciler) syncPairing(ctx context.Context, p model.Pairing) bool {
	channels := netaddr.Ordered(p)
	if strings.HasPrefix(p.LastError, model.NoticePending) {
		return s.retryNotice(ctx, p, channels)
	}
	ends, watched := remoteEnd[p.State]
	if !watched || len(channels) == 0 {
		return false
	}
	key := ""
	if p.State == model.StateActive {
		key = p.SharedKey
	}
	var remote protocol.StatusMessage
	err := protocol.CallPeer(ctx, channels, s.PanelPort, "GET", "/"+p.ID+"/status", nil, p.ID, key, &remote)
	if protocol.PeerGone(err) && !s.peerIsExpected(ctx, p, channels) {
		err = errors.New("os canais guardados respondem por outro servidor: o emparelhamento mantém-se até o reencontrar")
	}
	if protocol.PeerGone(err) {
		next := model.StateRevokedRemote
		if p.State == model.StatePendingOut {
			next = model.StateDeclinedRemote
		} else if p.State == model.StatePendingIn {
			next = model.StateCancelledRemote
		}
		_ = store.SetState(ctx, s.DB, p.ID, next, "o outro Bindnet já não reconhece este emparelhamento")
		s.Emit("🔌 Emparelhamento terminado", p.PeerName+" já não reconhece este emparelhamento.", true)
		return true
	}
	if err == nil && remote.Fingerprint != "" && remote.Fingerprint != p.PeerFingerprint {
		err = errors.New("o canal respondeu com outro servidor (fingerprint diferente)")
	}
	store.TouchContact(ctx, s.DB, p.ID, err)
	was := s.Reach.Set(p.ID, err != nil)
	if p.State == model.StateActive && (err != nil) != was {
		if err != nil {
			s.Emit("📡 "+p.PeerName+" sem resposta", "O Bindnet emparelhado deixou de responder; os serviços dele ficam indisponíveis até voltar.", true)
		} else {
			s.Emit("✅ "+p.PeerName+" voltou", "O Bindnet emparelhado voltou a responder.", false)
		}
	}
	if err != nil {
		return false
	}
	if next, ended := ends[remote.State]; ended {
		_ = store.SetState(ctx, s.DB, p.ID, next, "")
		s.Emit("🔌 Emparelhamento terminado", p.PeerName+" terminou o emparelhamento ("+remote.State+").", true)
		return true
	}
	if p.State != model.StateActive || remote.State != model.StateActive {
		return false
	}
	services, err := model.CleanServices(remote.OfferServices)
	if err != nil {
		return false
	}
	reshare, err := model.CleanReshare(remote.OfferReshare, services)
	if err != nil {
		return false
	}
	gateway := netaddr.NormalizeGateway(remote.Gateway)
	// Os canais e a CA do outro so entram vindos de uma resposta assinada;
	// os canais anunciados substituem os guardados (os IPs mudam).
	channelsNow, caNow := p.Channels, p.PeerCA
	if remote.Authenticated {
		if announced := netaddr.WithoutOwn(netaddr.Clean(remote.Channels)); len(announced) > 0 {
			channelsNow = announced
		}
		if protocol.ValidCA(remote.CA) == nil {
			caNow = remote.CA
		}
	}
	if remote.OfferEnabled == p.PeerOfferEnabled && strings.Join(services, ",") == strings.Join(p.PeerOfferServices, ",") && strings.Join(reshare, ",") == strings.Join(p.PeerOfferReshare, ",") &&
		sameTime(remote.ExpiresAt, p.PeerExpiresAt) && gateway == p.PeerGateway &&
		strings.Join(channelsNow, ",") == strings.Join(p.Channels, ",") && caNow == p.PeerCA {
		return false
	}
	s.Mu.Lock()
	defer s.Mu.Unlock()
	current, err := store.Get(ctx, s.DB, p.ID)
	if err != nil || current.State != model.StateActive {
		return false
	}
	current.PeerOfferEnabled, current.PeerOfferServices, current.PeerExpiresAt = remote.OfferEnabled, services, remote.ExpiresAt
	current.PeerOfferReshare = reshare
	current.Channels, current.PeerCA = channelsNow, caNow
	if gateway != "" || current.PeerGateway != "" {
		current.PeerGateway = gateway
	}
	if store.Save(ctx, s.DB, current) != nil {
		return false
	}
	before := p.PeerOfferServices
	if !p.PeerOfferEnabled {
		before = nil
	}
	after := services
	if !remote.OfferEnabled {
		after = nil
	}
	if added, removed := diffServices(before, after); len(added) > 0 {
		s.Emit("🔗 "+p.PeerName+" partilhou serviços", "Novo(s): "+strings.Join(added, ", "), true)
	} else if len(removed) > 0 {
		s.Emit("🔗 "+p.PeerName+" retirou serviços", "Retirado(s): "+strings.Join(removed, ", "), false)
	}
	return true
}

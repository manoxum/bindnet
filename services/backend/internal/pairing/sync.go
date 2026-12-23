package pairing

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"
)

// StartSyncLoop confirma periodicamente o estado de cada emparelhamento do
// outro lado, para os cartoes dos dois paineis mostrarem o estado real:
// um fim do outro lado que nao chegou (no desligado) e detetado aqui, e as
// mudancas de oferta/validade/gateway do outro lado sao copiadas.
func (s *Service) StartSyncLoop(ctx context.Context, interval time.Duration) {
	for {
		if changed := s.syncOnce(ctx); changed {
			s.changed()
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
		}
	}
}

func (s *Service) syncOnce(ctx context.Context) bool {
	pairings, err := listPairings(ctx, s.db)
	if err != nil {
		log.Printf("[backend] emparelhamentos: %v", err)
		return false
	}
	changed := false
	for _, p := range pairings {
		callCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		if s.syncPairing(callCtx, p) {
			changed = true
		}
		cancel()
	}
	locateCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if s.relocate(locateCtx, pairings) {
		changed = true
	}
	return changed
}

// remoteEnd traduz o estado do outro lado num fim local (ou "").
var remoteEnd = map[string]map[string]string{
	StatePendingOut: {StateDeclinedLocal: StateDeclinedRemote, StateCancelledRemote: StateCancelledLocal},
	StatePendingIn:  {StateCancelledLocal: StateCancelledRemote, StateDeclinedRemote: StateDeclinedLocal},
	StateActive:     {StateRevokedLocal: StateRevokedRemote, StateRevokedRemote: StateRevokedRemote},
}

func (s *Service) syncPairing(ctx context.Context, p Pairing) bool {
	channels := orderedChannels(p)
	if strings.HasPrefix(p.LastError, noticePending) {
		return s.retryNotice(ctx, p, channels)
	}
	ends, watched := remoteEnd[p.State]
	if !watched || len(channels) == 0 {
		return false
	}
	key := ""
	if p.State == StateActive {
		key = p.SharedKey
	}
	var remote statusMessage
	err := callPeer(ctx, channels, s.panelPort, "GET", "/"+p.ID+"/status", nil, p.ID, key, &remote)
	if peerGone(err) && !s.peerIsExpected(ctx, p, channels) {
		err = errors.New("os canais guardados respondem por outro servidor: o emparelhamento mantém-se até o reencontrar")
	}
	if peerGone(err) {
		next := StateRevokedRemote
		if p.State == StatePendingOut {
			next = StateDeclinedRemote
		} else if p.State == StatePendingIn {
			next = StateCancelledRemote
		}
		_ = setState(ctx, s.db, p.ID, next, "o outro Bindnet já não reconhece este emparelhamento")
		return true
	}
	if err == nil && remote.Fingerprint != "" && remote.Fingerprint != p.PeerFingerprint {
		err = errors.New("o canal respondeu com outro servidor (fingerprint diferente)")
	}
	touchContact(ctx, s.db, p.ID, err)
	s.reach.set(p.ID, err != nil)
	if err != nil {
		return false
	}
	if next, ended := ends[remote.State]; ended {
		_ = setState(ctx, s.db, p.ID, next, "")
		return true
	}
	if p.State != StateActive || remote.State != StateActive {
		return false
	}
	services, err := cleanServices(remote.OfferServices)
	if err != nil {
		return false
	}
	reshare, err := cleanReshare(remote.OfferReshare, services)
	if err != nil {
		return false
	}
	gateway := normalizeGateway(remote.Gateway)
	// Os canais e a CA do outro so entram vindos de uma resposta assinada;
	// os canais anunciados substituem os guardados (os IPs mudam).
	channelsNow, caNow := p.Channels, p.PeerCA
	if remote.Authenticated {
		if announced := withoutOwn(cleanChannels(remote.Channels)); len(announced) > 0 {
			channelsNow = announced
		}
		if validCA(remote.CA) == nil {
			caNow = remote.CA
		}
	}
	if remote.OfferEnabled == p.PeerOfferEnabled && strings.Join(services, ",") == strings.Join(p.PeerOfferServices, ",") && strings.Join(reshare, ",") == strings.Join(p.PeerOfferReshare, ",") &&
		sameTime(remote.ExpiresAt, p.PeerExpiresAt) && gateway == p.PeerGateway &&
		strings.Join(channelsNow, ",") == strings.Join(p.Channels, ",") && caNow == p.PeerCA {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, err := getPairing(ctx, s.db, p.ID)
	if err != nil || current.State != StateActive {
		return false
	}
	current.PeerOfferEnabled, current.PeerOfferServices, current.PeerExpiresAt = remote.OfferEnabled, services, remote.ExpiresAt
	current.PeerOfferReshare = reshare
	current.Channels, current.PeerCA = channelsNow, caNow
	if gateway != "" || current.PeerGateway != "" {
		current.PeerGateway = gateway
	}
	return savePairing(ctx, s.db, current) == nil
}

// retryNotice repete o aviso de fim que nao chegou ao outro lado.
func (s *Service) retryNotice(ctx context.Context, p Pairing, channels []string) bool {
	suffix, key := map[string]string{StateDeclinedLocal: "/decline", StateCancelledLocal: "/cancel", StateRevokedLocal: "/revoke"}[p.State], ""
	if suffix == "" {
		return false
	}
	if p.State == StateRevokedLocal {
		key = p.SharedKey
	}
	err := callPeer(ctx, channels, s.panelPort, "POST", "/"+p.ID+suffix, nil, p.ID, key, nil)
	if err != nil && !peerGone(err) {
		_ = setState(ctx, s.db, p.ID, p.State, noticePending+err.Error())
		return false
	}
	_ = setState(ctx, s.db, p.ID, p.State, "")
	return false
}

func sameTime(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Equal(*b)
}

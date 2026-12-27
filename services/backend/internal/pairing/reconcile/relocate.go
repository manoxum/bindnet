package reconcile

import (
	"context"
	"errors"
	"log"
	"time"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/netaddr"
	"bindnet/backend/internal/pairing/protocol"
	"bindnet/backend/internal/pairing/store"
)

// Os canais de um Bindnet (IPs) mudam de um dia para o outro; o que nao muda
// e o fingerprint. Quando todos os canais guardados de um emparelhamento
// ativo deixam de responder, procura-se na rede o fingerprint e o novo canal
// so e aceite se o outro provar a chave do emparelhamento (resposta de
// status assinada): o fingerprint localiza, a assinatura prova.

// SetLocator liga a busca na rede a este servico.
func (s *Reconciler) SetLocator(locate model.Locator) { s.locate = locate }

// peerIsExpected confirma, antes de dar um emparelhamento por terminado, que
// um dos canais responde mesmo pelo Bindnet esperado: o IP guardado pode ter
// passado para outro servidor, cuja recusa nao vale como a do outro lado.
func (s *Reconciler) peerIsExpected(ctx context.Context, p model.Pairing, channels []string) bool {
	for _, channel := range channels {
		var identity protocol.IdentityMessage
		if err := protocol.CallChannel(ctx, channel, s.PanelPort, "GET", "/identity", nil, "", "", &identity); err == nil && identity.Fingerprint == p.PeerFingerprint {
			return true
		}
	}
	return false
}

// relocate procura na rede os emparelhamentos ativos sem canal que responda.
func (s *Reconciler) relocate(ctx context.Context, pairings []model.Pairing) bool {
	if s.locate == nil {
		return false
	}
	now := time.Now()
	var lost []model.Pairing
	for _, p := range pairings {
		if p.Live(now) && s.Reach.IsFailing(p.ID) {
			lost = append(lost, p)
		}
	}
	if len(lost) == 0 || !s.Reach.Due(now) {
		return false
	}
	found, err := s.locate(ctx)
	if err != nil {
		log.Printf("[backend] emparelhamentos: busca na rede falhou: %v", err)
		return false
	}
	changed := false
	for _, p := range lost {
		for _, candidate := range found {
			if candidate.Fingerprint == p.PeerFingerprint && s.adoptChannel(ctx, p, candidate.Address) {
				changed = true
				break
			}
		}
	}
	return changed
}

// adoptChannel experimenta um canal novo e, se o outro lado o provar com a
// chave do emparelhamento, passa a usa-lo.
func (s *Reconciler) adoptChannel(ctx context.Context, p model.Pairing, address string) bool {
	channel := netaddr.NormalizeChannel(address)
	if channel == "" || netaddr.Own(channel) || netaddr.Contains(p.Channels, channel) {
		return false
	}
	var remote protocol.StatusMessage
	err := protocol.CallChannel(ctx, channel, s.PanelPort, "GET", "/"+p.ID+"/status", nil, p.ID, p.SharedKey, &remote)
	if err == nil && (!remote.Authenticated || remote.Fingerprint != p.PeerFingerprint || remote.State != model.StateActive) {
		err = errors.New("o canal não provou a chave do emparelhamento")
	}
	if err != nil {
		return false
	}
	s.Mu.Lock()
	defer s.Mu.Unlock()
	current, err := store.Get(ctx, s.DB, p.ID)
	if err != nil || current.State != model.StateActive {
		return false
	}
	current.Channels = netaddr.Merge([]string{channel}, netaddr.WithoutOwn(netaddr.Clean(remote.Channels)))
	now := time.Now()
	current.LastContactAt, current.LastError = &now, ""
	if store.Save(ctx, s.DB, current) != nil {
		return false
	}
	s.Reach.Set(p.ID, false)
	log.Printf("[backend] emparelhamento %s: %s reencontrado em %s", p.ID, p.PeerName, channel)
	return true
}

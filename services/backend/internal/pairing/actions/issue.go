package actions

import (
	"context"
	"errors"
	"strings"
	"time"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/netaddr"
	"bindnet/backend/internal/pairing/protocol"
	"bindnet/backend/internal/pairing/signing"
	"bindnet/backend/internal/pairing/store"
)

// Issue envia um pedido de emparelhamento para o endereco indicado. extra sao
// os outros canais do mesmo Bindnet (da busca na rede): os diretos e o
// gateway Pangolin ficam guardados e usados por ordem.
func (s *Actions) Issue(ctx context.Context, address string, extra []string, terms model.Terms) (model.Pairing, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	channel := netaddr.NormalizeChannel(address)
	if channel == "" {
		return model.Pairing{}, errors.New("use host:porta (rede) ou o endereço do gateway Pangolin (https://dominio)")
	}
	if err := terms.Validate(); err != nil {
		return model.Pairing{}, err
	}
	if terms.OfferAll {
		return model.Pairing{}, model.ErrOfferAll
	}
	if err := s.CheckOwnServices(ctx, terms.OfferServices); err != nil {
		return model.Pairing{}, err
	}
	me, err := s.Identity(ctx)
	if err != nil {
		return model.Pairing{}, err
	}
	private, public, err := signing.NewKeyPair()
	if err != nil {
		return model.Pairing{}, err
	}
	p := model.Pairing{ID: model.NewID(), Role: model.RoleIssuer, State: model.StatePendingOut, PrivateKey: private, PublicKey: public,
		OfferEnabled: terms.OfferEnabled, OfferServices: terms.OfferServices, OfferReshare: terms.OfferReshare, PeerOfferEnabled: terms.Consume, OfferExpiresAt: terms.OfferExpiresAt,
		PeerOfferServices: []string{}, ExpiresAt: terms.ExpiresAt, Channels: []string{}}
	for _, item := range append([]string{channel}, extra...) {
		item = netaddr.NormalizeChannel(item)
		switch {
		case item == "":
		case strings.HasPrefix(item, "https://"):
			if p.PeerGateway == "" {
				p.PeerGateway = item
			}
		default:
			p.Channels = netaddr.Merge(p.Channels, []string{item})
		}
	}
	peer, err := s.sendRequest(ctx, p, me, terms)
	if err != nil {
		return model.Pairing{}, err
	}
	if !protocol.FingerprintPattern.MatchString(peer.Fingerprint) {
		return model.Pairing{}, errors.New("o outro Bindnet não devolveu uma identidade válida")
	}
	if peer.Fingerprint == me.Fingerprint {
		return model.Pairing{}, errors.New("este endereço é o próprio Bindnet")
	}
	p.PeerFingerprint, p.PeerName = peer.Fingerprint, model.CleanName(peer.NodeName)
	if err := store.SupersedePending(ctx, s.DB, p.PeerFingerprint); err != nil {
		return model.Pairing{}, err
	}
	now := time.Now()
	p.LastContactAt = &now
	return p, store.Save(ctx, s.DB, p)
}

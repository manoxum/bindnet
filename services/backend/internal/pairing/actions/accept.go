package actions

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/netaddr"
	"bindnet/backend/internal/pairing/protocol"
	"bindnet/backend/internal/pairing/signing"
	"bindnet/backend/internal/pairing/store"
)

// Enquanto pendente, o pedido de consumo de cada lado fica guardado no campo
// da oferta do outro: em pending_out, PeerOfferEnabled = "este no pediu para
// usar os servicos do outro"; em pending_in, OfferEnabled = "o outro pediu
// para usar os servicos deste". Ao ativar passam a ser as ofertas reais.

// Accept aceita um pedido recebido com os termos deste lado.
func (s *Actions) Accept(ctx context.Context, id string, terms model.Terms) (model.Pairing, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	p, err := store.Get(ctx, s.DB, id)
	if err != nil {
		return p, err
	}
	if p.State != model.StatePendingIn {
		return p, model.ErrConflict
	}
	if terms.OfferEnabled && !p.OfferEnabled {
		return p, errors.New("o outro Bindnet não pediu para usar os seus serviços")
	}
	if terms.Consume && !p.PeerOfferEnabled {
		return p, errors.New("o outro Bindnet não oferece serviços")
	}
	if err := terms.Validate(); err != nil {
		return p, err
	}
	if terms.OfferAll && !p.Mobile {
		return p, model.ErrOfferAll
	}
	offered, err := s.Offerable(ctx, p, terms.OfferAll, terms.OfferServices)
	if err != nil {
		return p, err
	}
	me, err := s.Identity(ctx)
	if err != nil {
		return p, err
	}
	private, public, err := signing.NewKeyPair()
	if err != nil {
		return p, err
	}
	shared, err := signing.DeriveSharedKey(private, p.PeerPublicKey)
	if err != nil {
		return p, err
	}
	message := protocol.AcceptMessage{Fingerprint: me.Fingerprint, NodeName: me.NodeName, Gateway: me.Gateway, Channels: protocol.AnnouncedChannels(ctx, me), PublicKey: public,
		CA: me.CA, OfferEnabled: terms.OfferEnabled, OfferServices: offered, OfferReshare: terms.OfferReshare, Consume: terms.Consume, ExpiresAt: terms.ExpiresAt}
	if p.Mobile {
		// O celular nao recebe ligacoes: guarda-se a aceitacao e ele le-a.
		raw, err := json.Marshal(message)
		if err != nil {
			return p, err
		}
		p.MobileAccept = string(raw)
	} else if err := protocol.CallPeer(ctx, netaddr.Ordered(p), s.PanelPort, "POST", "/"+p.ID+"/accept", message, p.ID, shared, nil); err != nil {
		store.TouchContact(ctx, s.DB, p.ID, err)
		return p, err
	}
	now := time.Now()
	p.State, p.PrivateKey, p.PublicKey, p.SharedKey = model.StateActive, private, public, shared
	p.OfferAll = terms.OfferAll
	p.OfferExpiresAt = terms.OfferExpiresAt
	p.OfferEnabled, p.OfferServices, p.OfferReshare, p.ExpiresAt = terms.OfferEnabled, terms.OfferServices, terms.OfferReshare, terms.ExpiresAt
	p.PeerOfferEnabled = p.PeerOfferEnabled && terms.Consume
	p.LastContactAt, p.LastError = &now, ""
	if err := store.Save(ctx, s.DB, p); err != nil {
		return p, err
	}
	store.DropStale(ctx, s.DB, p.PeerFingerprint, p.ID)
	s.Changed()
	return p, nil
}

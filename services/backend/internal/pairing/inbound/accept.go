package inbound

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/netaddr"
	"bindnet/backend/internal/pairing/protocol"
	"bindnet/backend/internal/pairing/signing"
	"bindnet/backend/internal/pairing/store"
)

// Accept ativa um pedido enviado por este no.
func (s *Inbound) Accept(ctx context.Context, r *http.Request, id string, body []byte) (int, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	p, err := store.Get(ctx, s.DB, id)
	if err != nil {
		return http.StatusNotFound, err
	}
	if p.State != model.StatePendingOut {
		return http.StatusConflict, model.ErrConflict
	}
	var m protocol.AcceptMessage
	if err := json.Unmarshal(body, &m); err != nil {
		return http.StatusBadRequest, errors.New("corpo inválido")
	}
	if err := protocol.ValidateAccept(&m); err != nil {
		return http.StatusBadRequest, err
	}
	if m.Fingerprint != p.PeerFingerprint {
		return http.StatusForbidden, errors.New("a aceitação veio de outro Bindnet")
	}
	if p.Mobile { // so consome: nao oferece nada nem recebe ligacoes
		m.OfferEnabled, m.OfferServices, m.OfferReshare, m.Gateway, m.Channels = false, []string{}, []string{}, "", nil
	}
	shared, err := signing.DeriveSharedKey(p.PrivateKey, m.PublicKey)
	if err != nil {
		return http.StatusBadRequest, err
	}
	p.SharedKey = shared
	if !protocol.Verified(r, p, body) {
		return http.StatusUnauthorized, errors.New("assinatura inválida")
	}
	if m.OfferEnabled && !p.PeerOfferEnabled {
		return http.StatusBadRequest, errors.New("este Bindnet não pediu para usar os serviços do outro")
	}
	if m.Consume && !p.OfferEnabled {
		return http.StatusBadRequest, errors.New("este Bindnet não oferece serviços")
	}
	now := time.Now()
	p.State, p.PeerPublicKey, p.PeerCA, p.PeerName = model.StateActive, m.PublicKey, m.CA, m.NodeName
	if m.Gateway != "" {
		p.PeerGateway = m.Gateway
	}
	p.Channels = netaddr.Merge(p.Channels, netaddr.WithoutOwn(m.Channels))
	p.PeerOfferEnabled, p.PeerOfferServices, p.PeerOfferReshare, p.PeerExpiresAt = m.OfferEnabled, m.OfferServices, m.OfferReshare, m.ExpiresAt
	if !m.Consume {
		p.OfferEnabled, p.OfferServices = false, []string{}
	}
	p.LastContactAt, p.LastError = &now, ""
	if err := store.Save(ctx, s.DB, p); err != nil {
		return http.StatusInternalServerError, err
	}
	store.DropStale(ctx, s.DB, p.PeerFingerprint, p.ID)
	s.Emit("🤝 Emparelhamento ativo", p.PeerName+" aceitou o emparelhamento.", true)
	s.Changed()
	return http.StatusNoContent, nil
}

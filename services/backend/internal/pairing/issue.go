package pairing

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
)

// Issue envia um pedido de emparelhamento para o endereco indicado. extra sao
// os outros canais do mesmo Bindnet (da busca na rede): os diretos e o
// gateway Pangolin ficam guardados e usados por ordem.
func (s *Service) Issue(ctx context.Context, address string, extra []string, terms Terms) (Pairing, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	channel := normalizeChannel(address)
	if channel == "" {
		return Pairing{}, errors.New("use host:porta (rede) ou o endereço do gateway Pangolin (https://dominio)")
	}
	if err := terms.validate(); err != nil {
		return Pairing{}, err
	}
	if terms.OfferAll {
		return Pairing{}, errOfferAll
	}
	if err := s.checkOwnServices(ctx, terms.OfferServices); err != nil {
		return Pairing{}, err
	}
	me, err := s.identity(ctx)
	if err != nil {
		return Pairing{}, err
	}
	private, public, err := newKeyPair()
	if err != nil {
		return Pairing{}, err
	}
	p := Pairing{ID: newID(), Role: RoleIssuer, State: StatePendingOut, PrivateKey: private, PublicKey: public,
		OfferEnabled: terms.OfferEnabled, OfferServices: terms.OfferServices, OfferReshare: terms.OfferReshare, PeerOfferEnabled: terms.Consume, OfferExpiresAt: terms.OfferExpiresAt,
		PeerOfferServices: []string{}, ExpiresAt: terms.ExpiresAt, Channels: []string{}}
	for _, item := range append([]string{channel}, extra...) {
		item = normalizeChannel(item)
		switch {
		case item == "":
		case strings.HasPrefix(item, "https://"):
			if p.PeerGateway == "" {
				p.PeerGateway = item
			}
		default:
			p.Channels = mergeChannels(p.Channels, []string{item})
		}
	}
	peer, err := s.sendRequest(ctx, p, me, terms)
	if err != nil {
		return Pairing{}, err
	}
	if !fingerprintPattern.MatchString(peer.Fingerprint) {
		return Pairing{}, errors.New("o outro Bindnet não devolveu uma identidade válida")
	}
	if peer.Fingerprint == me.Fingerprint {
		return Pairing{}, errors.New("este endereço é o próprio Bindnet")
	}
	p.PeerFingerprint, p.PeerName = peer.Fingerprint, cleanName(peer.NodeName)
	if err := supersedePending(ctx, s.db, p.PeerFingerprint); err != nil {
		return Pairing{}, err
	}
	now := time.Now()
	p.LastContactAt = &now
	return p, savePairing(ctx, s.db, p)
}

// requestFor monta o pedido para UM canal: antes de o outro aceitar so vai o
// minimo (identidade, chave publica, o que oferece e o que pede) e um unico
// caminho de resposta - o IP de origem que este computador usa para chegar
// ao canal, ou o gateway proprio se o pedido vai pelo gateway do outro. Os
// outros canais, o gateway (num pedido direto) e o resto so seguem depois de
// aceite, pela sincronizacao assinada.
func (s *Service) requestFor(ctx context.Context, p Pairing, me Identity, terms Terms, channel string) requestMessage {
	message := requestMessage{ID: p.ID, Fingerprint: me.Fingerprint, NodeName: me.NodeName, DiscoverPort: me.DiscoverPort,
		PublicKey: p.PublicKey, CA: me.CA, OfferEnabled: terms.OfferEnabled, OfferServices: terms.OfferServices, OfferReshare: terms.OfferReshare,
		Consume: terms.Consume, ExpiresAt: terms.ExpiresAt, Channels: []string{}}
	if strings.HasPrefix(channel, "https://") {
		message.Gateway = me.Gateway
		return message
	}
	host, _, err := net.SplitHostPort(channel)
	if err != nil {
		return message
	}
	if info, ok := lookupHost(ctx, host); ok && info.Source != "" {
		message.Channels = cleanChannels([]string{net.JoinHostPort(info.Source, me.DiscoverPort)})
	}
	return message
}

// sendRequest entrega o pedido ao primeiro canal que responder; cada canal
// leva a sua propria mensagem (so o caminho de resposta muda).
func (s *Service) sendRequest(ctx context.Context, p Pairing, me Identity, terms Terms) (identityMessage, error) {
	var peer identityMessage
	channels := orderedChannels(p)
	if len(channels) == 0 {
		return peer, errors.New("nenhum canal conhecido para o outro Bindnet")
	}
	var failures []string
	for _, channel := range channels {
		err := callChannel(ctx, channel, s.panelPort, "POST", "/inbox", s.requestFor(ctx, p, me, terms, channel), "", "", &peer)
		if err == nil {
			return peer, nil
		}
		var refused *peerError
		if errors.As(err, &refused) {
			return peer, err
		}
		failures = append(failures, channel+": "+err.Error())
	}
	return peer, fmt.Errorf("o outro Bindnet não respondeu (%s)", strings.Join(failures, "; "))
}

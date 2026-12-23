package pairing

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Enquanto pendente, o pedido de consumo de cada lado fica guardado no campo
// da oferta do outro: em pending_out, PeerOfferEnabled = "este no pediu para
// usar os servicos do outro"; em pending_in, OfferEnabled = "o outro pediu
// para usar os servicos deste". Ao ativar passam a ser as ofertas reais.

// ErrConflict indica uma acao que o estado atual nao permite.
var ErrConflict = errors.New("o estado atual do emparelhamento não permite esta ação")

// checkOwnServices garante que so se oferecem nomes expostos na malha.
func (s *Service) checkOwnServices(ctx context.Context, services []string) error {
	for _, name := range services {
		var exists bool
		if err := s.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM mesh_exposures WHERE fqdn = $1)`, name).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("%s não é um serviço exposto na malha por este Bindnet", name)
		}
	}
	return nil
}

func (s *Service) activeWith(ctx context.Context, fingerprint string) (bool, error) {
	pairings, err := listPairings(ctx, s.db)
	if err != nil {
		return false, err
	}
	for _, p := range pairings {
		if p.PeerFingerprint == fingerprint && p.State == StateActive {
			return true, nil
		}
	}
	return false, nil
}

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
		OfferEnabled: terms.OfferEnabled, OfferServices: terms.OfferServices, PeerOfferEnabled: terms.Consume,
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
	message := requestMessage{ID: p.ID, Fingerprint: me.Fingerprint, NodeName: me.NodeName, Gateway: me.Gateway,
		DiscoverPort: me.DiscoverPort, Channels: announcedChannels(me), PublicKey: public, CA: me.CA, OfferEnabled: terms.OfferEnabled,
		OfferServices: terms.OfferServices, Consume: terms.Consume, ExpiresAt: terms.ExpiresAt}
	var peer identityMessage
	if err := callPeer(ctx, orderedChannels(p), s.panelPort, "POST", "/inbox", message, "", "", &peer); err != nil {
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

// Accept aceita um pedido recebido com os termos deste lado.
func (s *Service) Accept(ctx context.Context, id string, terms Terms) (Pairing, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := getPairing(ctx, s.db, id)
	if err != nil {
		return p, err
	}
	if p.State != StatePendingIn {
		return p, ErrConflict
	}
	if terms.OfferEnabled && !p.OfferEnabled {
		return p, errors.New("o outro Bindnet não pediu para usar os seus serviços")
	}
	if terms.Consume && !p.PeerOfferEnabled {
		return p, errors.New("o outro Bindnet não oferece serviços")
	}
	if err := terms.validate(); err != nil {
		return p, err
	}
	if err := s.checkOwnServices(ctx, terms.OfferServices); err != nil {
		return p, err
	}
	me, err := s.identity(ctx)
	if err != nil {
		return p, err
	}
	private, public, err := newKeyPair()
	if err != nil {
		return p, err
	}
	shared, err := deriveSharedKey(private, p.PeerPublicKey)
	if err != nil {
		return p, err
	}
	message := acceptMessage{Fingerprint: me.Fingerprint, NodeName: me.NodeName, Gateway: me.Gateway, Channels: announcedChannels(me), PublicKey: public,
		CA: me.CA, OfferEnabled: terms.OfferEnabled, OfferServices: terms.OfferServices, Consume: terms.Consume, ExpiresAt: terms.ExpiresAt}
	if err := callPeer(ctx, orderedChannels(p), s.panelPort, "POST", "/"+p.ID+"/accept", message, p.ID, shared, nil); err != nil {
		touchContact(ctx, s.db, p.ID, err)
		return p, err
	}
	now := time.Now()
	p.State, p.PrivateKey, p.PublicKey, p.SharedKey = StateActive, private, public, shared
	p.OfferEnabled, p.OfferServices, p.ExpiresAt = terms.OfferEnabled, terms.OfferServices, terms.ExpiresAt
	p.PeerOfferEnabled = p.PeerOfferEnabled && terms.Consume
	p.LastContactAt, p.LastError = &now, ""
	if err := savePairing(ctx, s.db, p); err != nil {
		return p, err
	}
	dropStale(ctx, s.db, p.PeerFingerprint, p.ID)
	s.changed()
	return p, nil
}

// End recusa (pedido recebido), cancela (pedido enviado) ou revoga (ativo).
// Vale logo deste lado; o aviso ao outro lado e o melhor esforco e fica a
// ser repetido pelo ciclo de sincronizacao se falhar.
func (s *Service) End(ctx context.Context, id string) (Pairing, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := getPairing(ctx, s.db, id)
	if err != nil {
		return p, err
	}
	var state, suffix, key string
	switch p.State {
	case StatePendingIn:
		state, suffix = StateDeclinedLocal, "/decline"
	case StatePendingOut:
		state, suffix = StateCancelledLocal, "/cancel"
	case StateActive:
		state, suffix, key = StateRevokedLocal, "/revoke", p.SharedKey
	default:
		return p, ErrConflict
	}
	notifyErr := callPeer(ctx, orderedChannels(p), s.panelPort, "POST", "/"+p.ID+suffix, nil, p.ID, key, nil)
	message := ""
	if notifyErr != nil && !peerGone(notifyErr) {
		message = noticePending + notifyErr.Error()
	}
	if err := setState(ctx, s.db, p.ID, state, message); err != nil {
		return p, err
	}
	p.State, p.LastError = state, message
	s.changed()
	return p, nil
}

// noticePending marca um fim que ainda nao chegou ao outro lado.
const noticePending = "aviso ao outro Bindnet pendente: "

// Forget apaga um emparelhamento que ja terminou.
func (s *Service) Forget(ctx context.Context, id string) error {
	p, err := getPairing(ctx, s.db, id)
	if err != nil {
		return err
	}
	if p.State == StateActive || p.State == StatePendingIn || p.State == StatePendingOut {
		return ErrConflict
	}
	return deletePairing(ctx, s.db, id)
}

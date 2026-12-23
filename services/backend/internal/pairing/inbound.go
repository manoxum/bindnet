package pairing

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"time"
)

// Endpoints publicos chamados pelo outro Bindnet (sem sessao do painel):
// o pedido so cria um registo pendente; o resto exige o id do pedido (que
// so os dois nos conhecem) e, depois de ativo, a assinatura HMAC.

const maxPendingIn = 20

func readBody(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	return io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
}

// verified confere a assinatura do pedido com a chave partilhada.
func verified(r *http.Request, p Pairing, body []byte) bool {
	if p.SharedKey == "" || r.Header.Get(HeaderPairingID) != p.ID {
		return false
	}
	return Verify(p.SharedKey, r.Method, r.URL.Path, r.Header.Get(HeaderTimestamp), r.Header.Get(HeaderSignature), body, time.Now()) == nil
}

// receiveRequest guarda um pedido recebido como pendente.
func (s *Service) receiveRequest(ctx context.Context, remoteIP string, m requestMessage) (identityMessage, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := validateRequest(&m); err != nil {
		return identityMessage{}, http.StatusBadRequest, err
	}
	me, err := s.identity(ctx)
	if err != nil {
		return identityMessage{}, http.StatusServiceUnavailable, err
	}
	if m.Fingerprint == me.Fingerprint {
		return identityMessage{}, http.StatusConflict, errors.New("pedido do próprio Bindnet")
	}
	if active, err := s.activeWith(ctx, m.Fingerprint); err != nil || active {
		return identityMessage{}, http.StatusConflict, errors.New("já existe um emparelhamento ativo com este Bindnet; revogue-o antes de pedir outro")
	}
	if err := supersedePending(ctx, s.db, m.Fingerprint); err != nil {
		return identityMessage{}, http.StatusInternalServerError, err
	}
	if count, err := countPendingIn(ctx, s.db); err != nil || count >= maxPendingIn {
		return identityMessage{}, http.StatusTooManyRequests, errors.New("pedidos pendentes demais neste Bindnet")
	}
	p := Pairing{ID: m.ID, Role: RoleReceiver, State: StatePendingIn, PeerFingerprint: m.Fingerprint, PeerName: m.NodeName,
		Channels: []string{}, PeerGateway: m.Gateway, PeerCA: m.CA, PeerPublicKey: m.PublicKey,
		OfferEnabled: m.Consume, OfferServices: []string{}, PeerOfferEnabled: m.OfferEnabled,
		PeerOfferServices: m.OfferServices, PeerOfferReshare: m.OfferReshare, PeerExpiresAt: m.ExpiresAt}
	// Pelo gateway o IP visto e o do proxy deste no: nao e canal do outro.
	if ip := net.ParseIP(remoteIP); ip != nil && !isHostOwn(ip) {
		p.Channels = []string{net.JoinHostPort(remoteIP, m.DiscoverPort)}
	}
	p.Channels = mergeChannels(p.Channels, withoutOwn(m.Channels))
	now := time.Now()
	p.LastContactAt = &now
	if _, err := getPairing(ctx, s.db, p.ID); err == nil {
		return identityMessage{}, http.StatusConflict, errors.New("pedido repetido")
	}
	if err := savePairing(ctx, s.db, p); err != nil {
		return identityMessage{}, http.StatusInternalServerError, err
	}
	s.emit("🤝 Pedido de emparelhamento", p.PeerName+" quer emparelhar com este Bindnet. Aceite ou recuse em Bindnets.", true)
	return identityMessage{Fingerprint: me.Fingerprint, NodeName: me.NodeName}, http.StatusOK, nil
}

// receiveAccept ativa um pedido enviado por este no.
func (s *Service) receiveAccept(ctx context.Context, r *http.Request, id string, body []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := getPairing(ctx, s.db, id)
	if err != nil {
		return http.StatusNotFound, err
	}
	if p.State != StatePendingOut {
		return http.StatusConflict, ErrConflict
	}
	var m acceptMessage
	if err := json.Unmarshal(body, &m); err != nil {
		return http.StatusBadRequest, errors.New("corpo inválido")
	}
	if err := validateAccept(&m); err != nil {
		return http.StatusBadRequest, err
	}
	if m.Fingerprint != p.PeerFingerprint {
		return http.StatusForbidden, errors.New("a aceitação veio de outro Bindnet")
	}
	shared, err := deriveSharedKey(p.PrivateKey, m.PublicKey)
	if err != nil {
		return http.StatusBadRequest, err
	}
	p.SharedKey = shared
	if !verified(r, p, body) {
		return http.StatusUnauthorized, errors.New("assinatura inválida")
	}
	if m.OfferEnabled && !p.PeerOfferEnabled {
		return http.StatusBadRequest, errors.New("este Bindnet não pediu para usar os serviços do outro")
	}
	if m.Consume && !p.OfferEnabled {
		return http.StatusBadRequest, errors.New("este Bindnet não oferece serviços")
	}
	now := time.Now()
	p.State, p.PeerPublicKey, p.PeerCA, p.PeerName = StateActive, m.PublicKey, m.CA, m.NodeName
	if m.Gateway != "" {
		p.PeerGateway = m.Gateway
	}
	p.Channels = mergeChannels(p.Channels, withoutOwn(m.Channels))
	p.PeerOfferEnabled, p.PeerOfferServices, p.PeerOfferReshare, p.PeerExpiresAt = m.OfferEnabled, m.OfferServices, m.OfferReshare, m.ExpiresAt
	if !m.Consume {
		p.OfferEnabled, p.OfferServices = false, []string{}
	}
	p.LastContactAt, p.LastError = &now, ""
	if err := savePairing(ctx, s.db, p); err != nil {
		return http.StatusInternalServerError, err
	}
	dropStale(ctx, s.db, p.PeerFingerprint, p.ID)
	s.emit("🤝 Emparelhamento ativo", p.PeerName+" aceitou o emparelhamento.", true)
	s.changed()
	return http.StatusNoContent, nil
}

// receiveEnd aplica um fim vindo do outro lado (recusa, cancelamento ou
// revogacao). Revogar exige assinatura; os pendentes so o id.
func (s *Service) receiveEnd(ctx context.Context, r *http.Request, id, action string, body []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := getPairing(ctx, s.db, id)
	if err != nil {
		return http.StatusNotFound, err
	}
	transitions := map[string][2]string{
		"decline": {StatePendingOut, StateDeclinedRemote},
		"cancel":  {StatePendingIn, StateCancelledRemote},
		"revoke":  {StateActive, StateRevokedRemote},
	}
	transition := transitions[action]
	if p.State != transition[0] {
		return http.StatusNoContent, nil // ja terminado deste lado: nada a fazer
	}
	if action == "revoke" && !verified(r, p, body) {
		return http.StatusUnauthorized, errors.New("assinatura inválida")
	}
	if err := setState(ctx, s.db, p.ID, transition[1], ""); err != nil {
		return http.StatusInternalServerError, err
	}
	s.changed()
	return http.StatusNoContent, nil
}

// status responde ao outro lado: so o estado sem assinatura; com ela, a
// oferta, a validade e o gateway deste no.
func (s *Service) status(ctx context.Context, r *http.Request, id string) (statusMessage, Pairing, bool, int) {
	p, err := getPairing(ctx, s.db, id)
	if err != nil {
		return statusMessage{}, p, false, http.StatusNotFound
	}
	me, _ := s.identity(ctx)
	message := statusMessage{State: p.State, Fingerprint: me.Fingerprint}
	signed := p.State == StateActive && verified(r, p, nil)
	if signed {
		message.OfferEnabled, message.OfferServices, message.OfferReshare, message.ExpiresAt, message.Gateway = p.OfferEnabled, p.OfferServices, p.OfferReshare, p.ExpiresAt, me.Gateway
		if !s.meshMode(ctx).CanSend() {
			// A malha deste no nao envia: o outro ve que nada e oferecido
			// (os termos guardados ficam, voltam quando o envio religar).
			message.OfferEnabled, message.OfferServices, message.OfferReshare = false, []string{}, []string{}
		}
		message.Channels, message.CA = announcedChannels(ctx, me), me.CA
	}
	return message, p, signed, http.StatusOK
}

// writeSignedStatus responde ao status; quando o pedido veio assinado a
// resposta tambem vai assinada com a chave partilhada, para o outro lado so
// confiar nos canais e na CA de quem tem a chave.
func writeSignedStatus(w http.ResponseWriter, r *http.Request, message statusMessage, p Pairing, signed bool) {
	body, err := json.Marshal(message)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if signed {
		timestamp := time.Now().Unix()
		w.Header().Set(HeaderTimestamp, strconv.FormatInt(timestamp, 10))
		w.Header().Set(HeaderSignature, Sign(p.SharedKey, responseMethod, r.URL.Path, timestamp, body))
	}
	_, _ = w.Write(body)
}

// identity responde so com o que ja e publico na descoberta (nome e
// fingerprint): serve ao outro lado para confirmar quem esta num canal antes
// de dar um emparelhamento por terminado.
func (s *Service) publicIdentity(ctx context.Context) (identityMessage, bool) {
	me, err := s.identity(ctx)
	return identityMessage{Fingerprint: me.Fingerprint, NodeName: me.NodeName}, err == nil
}

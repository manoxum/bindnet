package pairing

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"
)

// API usada por outros pacotes que falam com o outro Bindnet por um
// emparelhamento ativo (ex.: troca de ficheiros): procura o emparelhamento e
// devolve as bases HTTP do outro no por ordem de canais.

// ErrNotLive diz que o emparelhamento nao existe, nao esta ativo ou expirou.
var ErrNotLive = errors.New("emparelhamento inexistente, inativo ou expirado")

// LiveByID devolve o emparelhamento se estiver ativo e dentro da validade.
func (s *Service) LiveByID(ctx context.Context, id string) (Pairing, error) {
	if !uuidPattern.MatchString(id) {
		return Pairing{}, ErrNotLive
	}
	p, err := getPairing(ctx, s.db, id)
	if err != nil || !p.Live(time.Now()) || p.SharedKey == "" {
		return Pairing{}, ErrNotLive
	}
	return p, nil
}

// PeerBases devolve, por ordem, a base da API de emparelhamento do outro no
// em cada canal (diretos primeiro, depois o gateway). Acrescente o sufixo
// (por exemplo "/<id>/files/shared").
func (s *Service) PeerBases(p Pairing) []string {
	bases := make([]string, 0, len(p.Channels))
	for _, channel := range p.Channels {
		if base := pairingBase(channel, s.panelPort); base != "" {
			bases = append(bases, base)
		}
	}
	return bases
}

// SignedAt confere a assinatura de um pedido que ja chegou ao fim, contando a
// janela de tempo a partir de quando o pedido comecou (uma transferencia
// longa nao pode falhar por demorar).
func SignedAt(p Pairing, method, path, timestamp, signature string, body []byte, started time.Time) error {
	return Verify(p.SharedKey, method, path, timestamp, signature, body, started)
}

// ErrMeshOff: o modo da malha deste no nao deixa os outros usarem nada dele.
var ErrMeshOff = errors.New("este Bindnet não está a enviar serviços (modo da malha)")

// SignedMobile confere um pedido assinado vindo de um celular emparelhado e
// devolve o emparelhamento dele, vivo e com o envio da malha ligado.
func (s *Service) SignedMobile(r *http.Request, id string, body []byte) (Pairing, error) {
	p, err := s.LiveByID(r.Context(), id)
	if err != nil || !p.Mobile || !verified(r, p, body) {
		return Pairing{}, ErrNotLive
	}
	if !s.meshMode(r.Context()).CanSend() {
		return Pairing{}, ErrMeshOff
	}
	return p, nil
}

// MobileLive diz se o celular continua emparelhado e servido por este no.
func (s *Service) MobileLive(ctx context.Context, id string) (Pairing, bool) {
	p, err := s.LiveByID(ctx, id)
	return p, err == nil && p.Mobile && s.meshMode(ctx).CanSend()
}

// WriteSigned responde em JSON com a assinatura do emparelhamento, para o
// celular so confiar em quem tem a chave (o canal direto e HTTP).
func WriteSigned(w http.ResponseWriter, r *http.Request, p Pairing, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}
	timestamp := time.Now().Unix()
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set(HeaderTimestamp, strconv.FormatInt(timestamp, 10))
	w.Header().Set(HeaderSignature, Sign(p.SharedKey, responseMethod, r.URL.Path, timestamp, body))
	_, _ = w.Write(body)
}

// Notify avisa o dono no centro de notificacoes do painel.
func (s *Service) Notify(title, message string, external bool) { s.emit(title, message, external) }

// CallPeer faz um pedido JSON assinado ao outro no, pelo primeiro canal que
// responder. suffix comeca por "/<id do emparelhamento>/".
func (s *Service) CallPeer(ctx context.Context, p Pairing, method, suffix string, body, out any) error {
	return callPeer(ctx, orderedChannels(p), s.panelPort, method, suffix, body, p.ID, p.SharedKey, out)
}

// PeerStatus e o estado HTTP com que o outro no recusou; 0 se nao respondeu.
func PeerStatus(err error) int {
	var refused *peerError
	if errors.As(err, &refused) {
		return refused.status
	}
	return 0
}

// SignedLive confere um pedido assinado vindo de um no com emparelhamento vivo.
func (s *Service) SignedLive(r *http.Request, id string, body []byte) (Pairing, error) {
	p, err := s.LiveByID(r.Context(), id)
	if err != nil || !verified(r, p, body) {
		return Pairing{}, ErrNotLive
	}
	return p, nil
}

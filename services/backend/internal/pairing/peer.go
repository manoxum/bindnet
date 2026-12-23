package pairing

import (
	"context"
	"errors"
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

package node

import (
	"context"
	"net/http"
	"time"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/netaddr"
	"bindnet/backend/internal/pairing/protocol"
	"bindnet/backend/internal/pairing/store"
)

// API usada por outros pacotes que falam com o outro Bindnet por um
// emparelhamento ativo (ex.: troca de ficheiros): procura o emparelhamento e
// devolve as bases HTTP do outro no por ordem de canais.

// LiveByID devolve o emparelhamento se estiver ativo e dentro da validade.
func (s *Node) LiveByID(ctx context.Context, id string) (model.Pairing, error) {
	if !protocol.UUIDPattern.MatchString(id) {
		return model.Pairing{}, model.ErrNotLive
	}
	p, err := store.Get(ctx, s.DB, id)
	if err != nil || !p.Live(time.Now()) || p.SharedKey == "" {
		return model.Pairing{}, model.ErrNotLive
	}
	return p, nil
}

// PeerBases devolve, por ordem, a base da API de emparelhamento do outro no
// em cada canal (diretos primeiro, depois o gateway). Acrescente o sufixo
// (por exemplo "/<id>/files/shared").
func (s *Node) PeerBases(p model.Pairing) []string {
	bases := make([]string, 0, len(p.Channels))
	for _, channel := range p.Channels {
		if base := netaddr.Base(channel, s.PanelPort); base != "" {
			bases = append(bases, base)
		}
	}
	return bases
}

// SignedLive confere um pedido assinado vindo de um no com emparelhamento vivo.
func (s *Node) SignedLive(r *http.Request, id string, body []byte) (model.Pairing, error) {
	p, err := s.LiveByID(r.Context(), id)
	if err != nil || !protocol.Verified(r, p, body) {
		return model.Pairing{}, model.ErrNotLive
	}
	return p, nil
}

// CallPeer faz um pedido JSON assinado ao outro no, pelo primeiro canal que
// responder. suffix comeca por "/<id do emparelhamento>/".
func (s *Node) CallPeer(ctx context.Context, p model.Pairing, method, suffix string, body, out any) error {
	return protocol.CallPeer(ctx, netaddr.Ordered(p), s.PanelPort, method, suffix, body, p.ID, p.SharedKey, out)
}

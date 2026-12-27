package mobile

import (
	"context"
	"encoding/json"
	"net/http"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/protocol"
	"bindnet/backend/internal/pairing/store"
)

// Celular (app Android): um no que so consome. Pede o emparelhamento como
// qualquer Bindnet (POST /inbox com mobile=true), mas nao recebe ligacoes: a
// aceitacao fica guardada e ele le-a aqui; depois assina os pedidos (status,
// /discover/routes) e envia o token do emparelhamento como os outros nos.

// AcceptReply e a resposta a GET /{id}/accept: o estado e, quando o
// pedido ja foi aceite, a aceitacao (chave publica, CA, oferta, canais).
type AcceptReply struct {
	State  string                  `json:"state"`
	Accept *protocol.AcceptMessage `json:"accept,omitempty"`
}

// Accepted responde ao celular que espera a decisao do dono. So os
// emparelhamentos de celular respondem; o id (UUID que so os dois conhecem)
// e o segredo, como na recusa/cancelamento dos pendentes.
func (s *Phones) Accepted(ctx context.Context, id string) (AcceptReply, int) {
	p, err := store.Get(ctx, s.DB, id)
	if err != nil || !p.Mobile {
		return AcceptReply{}, http.StatusNotFound
	}
	reply := AcceptReply{State: p.State}
	if p.State == model.StateActive && p.MobileAccept != "" {
		var message protocol.AcceptMessage
		if json.Unmarshal([]byte(p.MobileAccept), &message) != nil {
			return AcceptReply{}, http.StatusInternalServerError
		}
		reply.Accept = &message
	}
	return reply, http.StatusOK
}

// ConsumeOnly tira do pedido de um celular o que ele nao pode cumprir: nao
// serve nomes nem tem canais para ser contactado.
func ConsumeOnly(m *protocol.RequestMessage) {
	m.OfferEnabled, m.OfferServices, m.OfferReshare = false, []string{}, []string{}
	m.Gateway, m.Channels = "", nil
}

package inbound

import (
	"context"
	"net/http"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/protocol"
	"bindnet/backend/internal/pairing/respond"
	"bindnet/backend/internal/pairing/store"
)

// Status responde ao outro lado: so o estado sem assinatura; com ela, a
// oferta, a validade e o gateway deste no.
func (s *Inbound) Status(ctx context.Context, r *http.Request, id string) (protocol.StatusMessage, model.Pairing, bool, int) {
	p, err := store.Get(ctx, s.DB, id)
	if err != nil {
		return protocol.StatusMessage{}, p, false, http.StatusNotFound
	}
	me, _ := s.Identity(ctx)
	message := protocol.StatusMessage{State: p.State, Fingerprint: me.Fingerprint}
	signed := p.State == model.StateActive && protocol.Verified(r, p, nil)
	if signed {
		if p.Mobile { // o celular nao e consultado: este e o unico sinal de vida
			store.TouchContact(ctx, s.DB, p.ID, nil)
		}
		message.OfferEnabled, message.OfferServices, message.OfferReshare, message.ExpiresAt, message.Gateway = p.OfferEnabled, p.OfferServices, p.OfferReshare, p.ExpiresAt, me.Gateway
		if p.OfferAll {
			message.OfferServices, _ = s.Offerable(ctx, p, true, nil)
		}
		if !s.MeshMode(ctx).CanSend() {
			// A malha deste no nao envia: o outro ve que nada e oferecido
			// (os termos guardados ficam, voltam quando o envio religar).
			message.OfferEnabled, message.OfferServices, message.OfferReshare = false, []string{}, []string{}
		}
		message.Channels, message.CA = protocol.AnnouncedChannels(ctx, me), me.CA
	}
	return message, p, signed, http.StatusOK
}

// writeSignedStatus responde ao status; quando o pedido veio assinado a
// resposta tambem vai assinada com a chave partilhada, para o outro lado so
// confiar nos canais e na CA de quem tem a chave.
func writeSignedStatus(w http.ResponseWriter, r *http.Request, message protocol.StatusMessage, p model.Pairing, signed bool) {
	if signed {
		protocol.WriteSigned(w, r, p, message)
		return
	}
	respond.JSON(w, http.StatusOK, message)
}

package pairing

import (
	"context"
	"net/http"
)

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
		if p.Mobile { // o celular nao e consultado: este e o unico sinal de vida
			touchContact(ctx, s.db, p.ID, nil)
		}
		message.OfferEnabled, message.OfferServices, message.OfferReshare, message.ExpiresAt, message.Gateway = p.OfferEnabled, p.OfferServices, p.OfferReshare, p.ExpiresAt, me.Gateway
		if p.OfferAll {
			message.OfferServices, _ = s.offerable(ctx, p, true, nil)
		}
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
	if signed {
		WriteSigned(w, r, p, message)
		return
	}
	writeJSON(w, http.StatusOK, message)
}

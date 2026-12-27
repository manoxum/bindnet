package actions

import (
	"context"
	"errors"
	"time"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/store"
)

// UpdateOffer troca os servicos que este no oferece ao outro num
// emparelhamento ativo (acrescentar ou retirar). O outro lado le a nova
// oferta (e as permissoes de repartilha, subconjunto dela) no proximo ciclo de
// sincronizacao (status assinado). Lista vazia deixa de oferecer qualquer
// servico; all (so celulares) oferece tudo o que este computador resolve.
func (s *Actions) UpdateOffer(ctx context.Context, id string, services, reshare []string, all bool, expiresAt *time.Time) (model.Pairing, error) {
	if expiresAt != nil && !expiresAt.After(time.Now()) {
		return model.Pairing{}, errors.New("a validade dos serviços tem de ficar no futuro")
	}
	s.Mu.Lock()
	defer s.Mu.Unlock()
	p, err := store.Get(ctx, s.DB, id)
	if err != nil {
		return p, err
	}
	if p.State != model.StateActive {
		return p, model.ErrConflict
	}
	if all && !p.Mobile {
		return p, model.ErrOfferAll
	}
	if all {
		services, reshare = nil, nil
	}
	cleaned, err := model.CleanServices(services)
	if err != nil {
		return p, err
	}
	if (all || len(cleaned) > 0) && !p.Live(time.Now()) {
		return p, errors.New("o emparelhamento expirou")
	}
	if _, err := s.Offerable(ctx, p, all, cleaned); err != nil {
		return p, err
	}
	kept, err := model.CleanReshare(reshare, cleaned)
	if err != nil {
		return p, err
	}
	p.OfferAll, p.OfferExpiresAt = all, expiresAt
	p.OfferEnabled, p.OfferServices, p.OfferReshare = all || len(cleaned) > 0, cleaned, kept
	if err := store.Save(ctx, s.DB, p); err != nil {
		return p, err
	}
	s.Changed()
	s.PushChanged(p)
	return p, nil
}

package pairing

import (
	"context"
	"errors"
	"time"
)

// UpdateOffer troca os servicos que este no oferece ao outro num
// emparelhamento ativo (acrescentar ou retirar). O outro lado le a nova
// oferta no proximo ciclo de sincronizacao (status assinado). Lista vazia
// deixa de oferecer qualquer servico.
func (s *Service) UpdateOffer(ctx context.Context, id string, services []string) (Pairing, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := getPairing(ctx, s.db, id)
	if err != nil {
		return p, err
	}
	if p.State != StateActive {
		return p, ErrConflict
	}
	cleaned, err := cleanServices(services)
	if err != nil {
		return p, err
	}
	if len(cleaned) > 0 && !p.Live(time.Now()) {
		return p, errors.New("o emparelhamento expirou")
	}
	if err := s.checkOwnServices(ctx, cleaned); err != nil {
		return p, err
	}
	p.OfferEnabled, p.OfferServices = len(cleaned) > 0, cleaned
	if err := savePairing(ctx, s.db, p); err != nil {
		return p, err
	}
	s.changed()
	return p, nil
}

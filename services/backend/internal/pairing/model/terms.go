package model

import (
	"errors"
	"time"
)

// Terms e o que um lado decide ao emitir ou aceitar.
type Terms struct {
	OfferEnabled  bool     `json:"offerEnabled"`
	OfferServices []string `json:"offerServices"`
	// OfferAll (so celulares): tudo o que este computador resolve.
	OfferAll bool `json:"offerAll"`
	// OfferReshare: servicos da oferta que o outro pode repartilhar (saltos).
	OfferReshare []string   `json:"offerReshare"`
	Consume      bool       `json:"consume"`
	ExpiresAt    *time.Time `json:"expiresAt,omitempty"`
	// OfferExpiresAt: validade so dos servicos oferecidos.
	OfferExpiresAt *time.Time `json:"offerExpiresAt,omitempty"`
}

func (t *Terms) Validate() error {
	services, err := CleanServices(t.OfferServices)
	if err != nil {
		return err
	}
	if !t.OfferEnabled {
		t.OfferAll = false
	}
	if !t.OfferEnabled || t.OfferAll {
		services = []string{}
	}
	reshare, err := CleanReshare(t.OfferReshare, services)
	if err != nil {
		return err
	}
	if t.OfferEnabled && !t.OfferAll && len(services) == 0 {
		return errors.New("escolha pelo menos um serviço exposto para oferecer")
	}
	// Sem servicos em nenhum sentido, o emparelhamento serve so para as sessoes
	// de controle e de ecra externo.
	if !t.OfferEnabled {
		t.OfferExpiresAt = nil
	}
	if t.OfferExpiresAt != nil && !t.OfferExpiresAt.After(time.Now()) {
		return errors.New("a validade dos serviços tem de ficar no futuro")
	}
	if t.ExpiresAt != nil && !t.ExpiresAt.After(time.Now()) {
		return errors.New("a validade tem de ficar no futuro")
	}
	t.OfferServices, t.OfferReshare = services, reshare
	return nil
}

package bindnet

import (
	"context"
	"errors"
	"net/http"
	"net/url"
)

// Offer é a sessão de serviços de um emparelhamento: o que este computador oferece.
type Offer struct {
	ID             string   `json:"id"`
	Mobile         bool     `json:"mobile"`
	OfferEnabled   bool     `json:"offerEnabled"`
	OfferAll       bool     `json:"offerAll"`
	OfferServices  []string `json:"offerServices"`
	OfferReshare   []string `json:"offerReshare"`
	OfferExpiresAt string   `json:"offerExpiresAt,omitempty"`
}

// Offer lê o que se oferece a um nó.
func (c *Client) Offer(ctx context.Context, id string) (Offer, error) {
	var offers []Offer
	if err := c.Call(ctx, http.MethodGet, "/mesh/pairings", nil, &offers); err != nil {
		return Offer{}, err
	}
	for _, offer := range offers {
		if offer.ID == id {
			return offer, nil
		}
	}
	return Offer{}, errors.New("Este emparelhamento já não existe.")
}

// SetOffer troca a oferta; sem serviços e sem «tudo», termina a sessão.
func (c *Client) SetOffer(ctx context.Context, id string, terms map[string]any) error {
	return c.Call(ctx, http.MethodPut, "/mesh/pairings/"+url.PathEscape(id)+"/offer", terms, nil)
}

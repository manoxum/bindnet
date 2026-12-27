package domains

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"bindnet/backend/internal/pangolin/accounts"
	"bindnet/backend/internal/pangolin/api"
	"bindnet/backend/internal/pangolin/publication"
)

type domainOption struct {
	FullDomain string `json:"fullDomain"`
	DomainID   string `json:"domainId"`
	Namespace  string `json:"domainNamespaceId"`
}
type domainAvailability struct {
	AvailabilityKnown bool           `json:"availabilityKnown"`
	Message           string         `json:"message,omitempty"`
	Available         bool           `json:"available"`
	Options           []domainOption `json:"options"`
}

func domainOptions(ctx context.Context, c *api.Client, subdomain string) (domainAvailability, error) {
	result := domainAvailability{Options: []domainOption{}}
	if len(subdomain) > 63 || !publication.SubdomainPattern.MatchString(subdomain) {
		return result, fmt.Errorf("informe um subdomínio válido para consultar os domínios gratuitos")
	}
	err := c.Call(ctx, "GET", "/domain/check-namespace-availability?subdomain="+url.QueryEscape(subdomain), nil, &result)
	if result.Options == nil {
		result.Options = []domainOption{}
	}
	if remote, ok := err.(*api.Error); ok && remote.Status == 404 {
		return knownDomainOptions(ctx, c, subdomain)
	}
	result.AvailabilityKnown = err == nil
	return result, err
}
func (s *Service) listDomainOptions(w http.ResponseWriter, r *http.Request, c *api.Client) error {
	subdomain := r.URL.Query().Get("subdomain")
	if len(subdomain) > 63 || !publication.SubdomainPattern.MatchString(subdomain) {
		http.Error(w, "subdomínio inválido", 400)
		return nil
	}
	options, err := domainOptions(r.Context(), c, subdomain)
	if err != nil {
		return err
	}
	accounts.WriteJSON(w, options)
	return nil
}

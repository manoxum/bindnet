package resources

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"bindnet/backend/internal/pangolin/accounts"
	"bindnet/backend/internal/pangolin/api"
	"bindnet/backend/internal/pangolin/domains"
	"bindnet/backend/internal/pangolin/publication"
)

func (s *Service) listResources(w http.ResponseWriter, r *http.Request, c *api.Client) error {
	remote, err := c.Resources(r.Context())
	if err != nil {
		return err
	}
	ids, err := s.ResourceIDs(r.Context(), c.Config.ID)
	if err != nil {
		return fmt.Errorf("não foi possível ler os recursos geridos")
	}
	localDomains, err := s.ResourceDomains(r.Context(), c.Config.ID)
	if err != nil {
		return fmt.Errorf("não foi possível ler os domínios publicados")
	}
	expiries, err := s.previews.ResourceExpiries(r.Context(), c.Config.ID)
	if err != nil {
		return fmt.Errorf("não foi possível ler as validades das pré-visualizações")
	}
	found := map[int]bool{}
	for i := range remote {
		_, remote[i].Managed = ids[remote[i].ResourceID]
		remote[i].LocalDomain = localDomains[remote[i].ResourceID]
		if at, ok := expiries[remote[i].ResourceID]; ok {
			remote[i].ExpiresAt = &at
		}
		found[remote[i].ResourceID] = true
	}
	for id := range ids {
		if !found[id] {
			remote = append(remote, api.Resource{ResourceID: id, Name: "Recurso ausente no Pangolin", Managed: true, Targets: []api.Target{}})
		}
	}
	accounts.WriteJSON(w, remote)
	return nil
}

func (s *Service) createResource(w http.ResponseWriter, r *http.Request, c *api.Client) error {
	var request publication.Request
	if err := accounts.Decode(w, r, &request); err != nil {
		http.Error(w, err.Error(), 400)
		return nil
	}
	input, err := request.Resource(request.SiteID)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return nil
	}
	if _, err := s.LocalSite(r.Context(), c.Config.ID, input.SiteID); err != nil {
		http.Error(w, err.Error(), 400)
		return nil
	}
	if err := domains.ValidateDomain(r.Context(), c, input); err != nil {
		http.Error(w, err.Error(), 400)
		return nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 90*time.Second)
	defer cancel()
	created, err := s.ProvisionResource(ctx, c, input)
	if err != nil {
		return err
	}
	s.Record(r, "pangolin_resource_created", created.ResourceID)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	accounts.WriteJSON(w, created)
	return nil
}

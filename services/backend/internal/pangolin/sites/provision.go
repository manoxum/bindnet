package sites

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"bindnet/backend/internal/pangolin/accounts"
	"bindnet/backend/internal/pangolin/api"
	"bindnet/backend/internal/pangolin/domains"
	"bindnet/backend/internal/pangolin/publication"
)

func (s *Service) createSite(w http.ResponseWriter, r *http.Request, c *api.Client) (resultErr error) {
	var input publication.Request
	if err := accounts.Decode(w, r, &input); err != nil {
		http.Error(w, err.Error(), 400)
		return nil
	}
	resource, err := input.Resource(1)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return nil
	}
	input.Name = resource.Name
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 180*time.Second)
	defer cancel()
	ctx = context.WithValue(ctx, publication.ProgressKey{}, publication.ProgressCallback(func(stage, message string, siteID, resourceID int) {
		s.progress.Stage(c.Config.ID, stage, message, siteID, resourceID)
	}))
	r = r.WithContext(ctx)
	publication.ReportProgress(ctx, "validating", "Validando domínio público no Pangolin", 0, 0)
	defer func() { s.progress.Finish(c.Config.ID, resultErr) }()
	if err := domains.ValidateDomain(ctx, c, resource); err != nil {
		return err
	}
	publication.ReportProgress(ctx, "site", "Criando site e guardando credenciais", 0, 0)

	site, err := s.provisionSite(ctx, c, input.Name)
	if err != nil {
		return err
	}
	s.Record(r, "pangolin_site_created", site.SiteID)
	publication.ReportProgress(ctx, "connector", "Baixando imagem e iniciando o conector Newt (até 90 segundos)", site.SiteID, 0)
	if err = s.connectors.StartLocalConnector(ctx, c.Config.ID, site.SiteID, c.Config.Endpoint, site); err != nil {
		return fmt.Errorf("site %d criado; conector não confirmado. Inicie-o na aba Sites e crie o recurso após conferir o estado", site.SiteID)
	}
	s.Record(r, "pangolin_connector_start", site.SiteID)
	publication.ReportProgress(ctx, "connecting", "Aguardando o túnel ficar online no Pangolin (até 60 segundos)", site.SiteID, 0)
	if err = c.WaitSiteOnline(ctx, site.SiteID); err != nil {
		return fmt.Errorf("site %d e conector criados, mas a conexão Cloud não foi confirmada; nenhum recurso foi publicado. Confira o conector na aba Sites e crie o recurso após ficar online: %w", site.SiteID, err)
	}
	site.Online = true
	publication.ReportProgress(ctx, "resource", "Criando recurso público e alvo nginx", site.SiteID, 0)
	resource.SiteID = site.SiteID
	created, err := s.resources.ProvisionResource(ctx, c, resource)
	if err != nil {
		return fmt.Errorf("site %d guardado; o recurso não ficou pronto. Consulte a lista de serviços antes de repetir: %w", site.SiteID, err)
	}
	s.Record(r, "pangolin_resource_created", created.ResourceID)
	publication.ReportProgress(ctx, "activating", "Ativando o recurso no Pangolin", site.SiteID, created.ResourceID)
	if err = c.Call(ctx, "POST", "/public-resource/"+strconv.Itoa(created.ResourceID), map[string]bool{"enabled": true}, nil); err != nil {
		return fmt.Errorf("site %d e conector criados; não foi possível confirmar a ativação do recurso %d. Consulte a lista antes de repetir", site.SiteID, created.ResourceID)
	}
	s.Record(r, "pangolin_resource_updated", created.ResourceID)
	site.LocalDomain = resource.LocalDomain
	site.ResourceID = created.ResourceID
	site.PublicDomain = created.FullDomain
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	accounts.WriteJSON(w, site)
	return nil
}

func (s *Service) provisionSite(ctx context.Context, c *api.Client, name string) (api.Site, error) {
	var created struct {
		SiteID int    `json:"siteId"`
		NewtID string `json:"newtId"`
		Secret string `json:"secret"`
	}
	if err := c.Call(ctx, "PUT", c.OrgPath("/site"), map[string]any{"name": name, "type": "newt"}, &created); err != nil {
		return api.Site{}, err
	}
	site := api.Site{SiteID: created.SiteID, Name: name, NewtID: created.NewtID, Secret: created.Secret, Type: "newt", Managed: true}
	if site.SiteID <= 0 {
		return site, fmt.Errorf("Pangolin retornou um site sem identificador; verifique-o antes de repetir")
	}
	if site.NewtID == "" || site.Secret == "" {
		if err := c.Remove(ctx, "/site/"+strconv.Itoa(site.SiteID)); err != nil {
			return site, fmt.Errorf("site remoto %d sem credenciais válidas; remova-o no Pangolin antes de repetir", site.SiteID)
		}
		return site, fmt.Errorf("credenciais inválidas; o site remoto foi removido")
	}
	if err := accounts.InsertSite(ctx, s.DB, c.Config.ID, site); err != nil {
		if cleanup := c.Remove(ctx, "/site/"+strconv.Itoa(site.SiteID)); cleanup != nil {
			return site, fmt.Errorf("não foi possível guardar nem remover o site remoto %d; remova-o no Pangolin", site.SiteID)
		}
		return site, fmt.Errorf("não foi possível guardar o site; o site remoto foi removido")
	}
	return site, nil
}

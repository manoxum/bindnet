package resources

import (
	"context"
	"fmt"
	"strconv"

	"bindnet/backend/internal/pangolin/api"
	"bindnet/backend/internal/pangolin/publication"
)

// ProvisionResource prepara o recurso antes de expor qualquer destino local.
func (s *Service) ProvisionResource(ctx context.Context, c *api.Client, input publication.ResourceRequest) (api.Resource, error) {
	var created api.Resource
	if err := c.Call(ctx, "PUT", c.OrgPath("/public-resource"), input.RemoteBody(), &created); err != nil {
		return created, err
	}
	if created.ResourceID <= 0 {
		return created, fmt.Errorf("Pangolin retornou um recurso sem identificador; verifique-o antes de repetir")
	}
	id := created.ResourceID
	path := "/public-resource/" + strconv.Itoa(id)
	if _, err := s.DB.ExecContext(ctx, `INSERT INTO pangolin_account_resources(resource_id,site_id,local_domain,account_id) VALUES($1,$2,$3,$4)`, id, input.SiteID, input.LocalDomain, c.Config.ID); err != nil {
		if cleanup := c.Remove(ctx, path); cleanup != nil {
			return created, fmt.Errorf("falha ao guardar o recurso remoto %d; remova-o no Pangolin antes de repetir", id)
		}
		return created, fmt.Errorf("não foi possível guardar o recurso; o recurso remoto foi removido")
	}
	settings := map[string]any{"enabled": false}
	if input.LocalDomain != "" {
		// Host escolhe o virtual host nginx; SNI escolhe o certificado no HTTPS.
		settings["setHostHeader"] = input.LocalDomain
		if input.Method == "https" {
			settings["tlsServerName"] = input.LocalDomain
		}
	}
	publication.ReportProgress(ctx, "target", "Configurando Host, SNI e alvo nginx", input.SiteID, id)
	err := c.Call(ctx, "POST", path, settings, nil)
	if err == nil {
		err = c.Call(ctx, "PUT", path+"/target", input.TargetBody(), nil)
	}
	if err != nil {
		if cleanup := c.Remove(ctx, path); cleanup == nil {
			_, _ = s.DB.ExecContext(ctx, `DELETE FROM pangolin_account_resources WHERE resource_id=$1 AND account_id=$2`, id, c.Config.ID)
		}
		return created, fmt.Errorf("falha ao preparar o recurso %d; atualize a lista e remova eventual recurso pendente: %w", id, err)
	}
	created.Enabled = false
	created.Managed = true
	created.LocalDomain = input.LocalDomain
	return created, nil
}

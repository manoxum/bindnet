package sites

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"bindnet/backend/internal/pangolin/accounts"
	"bindnet/backend/internal/pangolin/api"
)

func (s *Service) listSites(w http.ResponseWriter, r *http.Request, c *api.Client) error {
	remote, err := c.Sites(r.Context())
	if err != nil {
		return err
	}
	local, err := accounts.ManagedSites(r.Context(), s.DB, c.Config.ID)
	if err != nil {
		return fmt.Errorf("não foi possível ler os sites geridos")
	}
	ids := map[int]bool{}
	for i := range remote {
		ids[remote[i].SiteID] = true
		for _, site := range local {
			if site.SiteID == remote[i].SiteID {
				remote[i].Managed = true
			}
		}
	}
	// Mantém visíveis conectores cujo site foi apagado diretamente no Pangolin.
	for _, site := range local {
		if !ids[site.SiteID] {
			remote = append(remote, site)
		}
	}
	accounts.WriteJSON(w, remote)
	return nil
}

func (s *Service) deleteSite(w http.ResponseWriter, r *http.Request, c *api.Client) error {
	id, err := accounts.PathID(r)
	if err != nil {
		return err
	}
	if _, err = s.LocalSite(r.Context(), c.Config.ID, id); err != nil {
		return err
	}
	var count int
	if err = s.DB.QueryRowContext(r.Context(), `SELECT count(*) FROM pangolin_account_resources WHERE site_id=$1 AND account_id=$2`, id, c.Config.ID).Scan(&count); err != nil {
		return fmt.Errorf("não foi possível verificar os recursos do site")
	}
	if count > 0 {
		http.Error(w, "remova primeiro os recursos geridos deste site", 409)
		return nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 60*time.Second)
	defer cancel()
	path := accounts.ConnectorPath(c.Config.ID, id)
	if err = s.Worker.Call(ctx, "DELETE", path, nil, nil); err != nil {
		return fmt.Errorf("não foi possível remover o conector local; o site remoto foi preservado")
	}
	if err = c.Remove(ctx, "/site/"+strconv.Itoa(id)); err != nil {
		return err
	}
	if _, err = s.DB.ExecContext(ctx, `DELETE FROM pangolin_account_sites WHERE site_id=$1 AND account_id=$2`, id, c.Config.ID); err != nil {
		return fmt.Errorf("site removido no Pangolin; repita para limpar o cadastro local")
	}
	s.Record(r, "pangolin_site_deleted", id)
	w.WriteHeader(http.StatusNoContent)
	return nil
}
func (s *Service) publicationStatus(w http.ResponseWriter, r *http.Request, c *api.Client) error {
	accounts.WriteJSON(w, s.progress.Status(c.Config.ID))
	return nil
}

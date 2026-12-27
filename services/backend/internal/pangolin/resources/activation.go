package resources

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"bindnet/backend/internal/pangolin/accounts"
	"bindnet/backend/internal/pangolin/api"
)

func (s *Service) updateResource(w http.ResponseWriter, r *http.Request, c *api.Client) error {
	id, err := accounts.PathID(r)
	if err != nil {
		return err
	}
	ids, err := s.ResourceIDs(r.Context(), c.Config.ID)
	if err != nil {
		return fmt.Errorf("não foi possível consultar os recursos geridos")
	}
	if _, ok := ids[id]; !ok {
		http.Error(w, "este recurso não é gerido pelo Bindnet", 403)
		return nil
	}
	var input struct {
		Enabled *bool `json:"enabled"`
	}
	if err = accounts.Decode(w, r, &input); err != nil || input.Enabled == nil {
		http.Error(w, "informe enabled", 400)
		return nil
	}
	if *input.Enabled {
		targets, err := c.Targets(r, id)
		if err != nil {
			return err
		}
		ready := false
		for _, target := range targets {
			if target.Enabled && target.SiteID == ids[id] && target.IP != "" && target.Port > 0 {
				ready = true
			}
		}
		if !ready {
			http.Error(w, "recurso sem destino gerido válido; configure o destino antes de ativar", 409)
			return nil
		}
		online, err := c.SiteOnline(r.Context(), ids[id])
		if err != nil {
			return err
		}
		if !online {
			http.Error(w, "site offline no Pangolin; inicie o conector na aba Sites e aguarde ficar online antes de ativar o serviço", http.StatusConflict)
			return nil
		}
	}
	if err = c.Call(r.Context(), "POST", "/public-resource/"+strconv.Itoa(id), map[string]bool{"enabled": *input.Enabled}, nil); err != nil {
		return err
	}
	s.Record(r, "pangolin_resource_updated", id)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Service) deleteResource(w http.ResponseWriter, r *http.Request, c *api.Client) error {
	id, err := accounts.PathID(r)
	if err != nil {
		return err
	}
	ids, err := s.ResourceIDs(r.Context(), c.Config.ID)
	if err != nil {
		return fmt.Errorf("não foi possível consultar os recursos geridos")
	}
	if _, ok := ids[id]; !ok {
		http.Error(w, "este recurso não é gerido pelo Bindnet", 403)
		return nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 40*time.Second)
	defer cancel()
	if err = c.Remove(ctx, "/public-resource/"+strconv.Itoa(id)); err != nil {
		return err
	}
	if _, err = s.DB.ExecContext(ctx, `DELETE FROM pangolin_account_resources WHERE resource_id=$1 AND account_id=$2`, id, c.Config.ID); err != nil {
		return fmt.Errorf("recurso remoto removido; repita para limpar o cadastro local")
	}
	s.Record(r, "pangolin_resource_deleted", id)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

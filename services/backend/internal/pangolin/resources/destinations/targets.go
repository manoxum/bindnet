package destinations

import (
	"fmt"
	"net/http"

	"bindnet/backend/internal/pangolin/accounts"
	"bindnet/backend/internal/pangolin/api"
)

func (s *Service) listTargets(w http.ResponseWriter, r *http.Request, c *api.Client) error {
	id, err := accounts.PathID(r)
	if err != nil {
		return err
	}
	ids, err := s.ResourceIDs(r.Context(), c.Config.ID)
	if err != nil {
		return fmt.Errorf("não foi possível consultar os recursos geridos")
	}
	if _, ok := ids[id]; !ok {
		http.Error(w, "recurso não gerido pelo Bindnet", 403)
		return nil
	}
	targets, err := c.Targets(r, id)
	if err != nil {
		return err
	}
	accounts.WriteJSON(w, targets)
	return nil
}

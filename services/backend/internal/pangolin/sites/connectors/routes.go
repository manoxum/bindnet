package connectors

import (
	"fmt"
	"net/http"

	"bindnet/backend/internal/pangolin/accounts"
	"bindnet/backend/internal/pangolin/api"
)

func (s *Service) connectorStatus(w http.ResponseWriter, r *http.Request, c *api.Client) error {
	id, err := accounts.PathID(r)
	if err != nil {
		return err
	}
	if _, err = s.LocalSite(r.Context(), c.Config.ID, id); err != nil {
		return err
	}
	var status struct {
		Running bool   `json:"running"`
		Status  string `json:"status"`
		Image   string `json:"image"`
		Health  string `json:"health"`
	}
	if err = s.Worker.Call(r.Context(), "GET", accounts.ConnectorPath(c.Config.ID, id)+"/status", nil, &status); err != nil {
		return fmt.Errorf("não foi possível consultar o conector no worker")
	}
	accounts.WriteJSON(w, status)
	return nil
}
func (s *Service) startConnector(w http.ResponseWriter, r *http.Request, c *api.Client) error {
	return s.connectorAction(w, r, c, true)
}
func (s *Service) stopConnector(w http.ResponseWriter, r *http.Request, c *api.Client) error {
	return s.connectorAction(w, r, c, false)
}
func (s *Service) connectorAction(w http.ResponseWriter, r *http.Request, c *api.Client, start bool) error {
	id, err := accounts.PathID(r)
	if err != nil {
		return err
	}
	site, err := s.LocalSite(r.Context(), c.Config.ID, id)
	if err != nil {
		return err
	}
	if err = s.setConnectorDesiredState(r.Context(), c.Config.ID, id, start); err != nil {
		return err
	}
	action := "stop"
	if start {
		action = "start"
		err = s.StartLocalConnector(r.Context(), c.Config.ID, id, c.Config.Endpoint, site)
	} else {
		err = s.Worker.Slow().Call(r.Context(), "POST", accounts.ConnectorPath(c.Config.ID, id)+"/stop", nil, nil)
	}
	if err != nil {
		return fmt.Errorf("não foi possível executar %s no conector Newt; consulte o estado antes de repetir", action)
	}
	s.Record(r, "pangolin_connector_"+action, id)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

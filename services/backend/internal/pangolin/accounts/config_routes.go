package accounts

import (
	"fmt"
	"net/http"
	"strings"

	"bindnet/backend/internal/pangolin/api"
)

type configRequest struct {
	Name     string  `json:"name"`
	APIURL   string  `json:"apiUrl"`
	Endpoint string  `json:"endpoint"`
	OrgID    string  `json:"orgId"`
	APIKey   *string `json:"apiKey"`
}

func (input configRequest) config(old api.Config) (api.Config, error) {
	c := api.Config{ID: old.ID, Name: strings.TrimSpace(input.Name), APIURL: strings.TrimRight(strings.TrimSpace(input.APIURL), "/"), Endpoint: strings.TrimRight(strings.TrimSpace(input.Endpoint), "/"), OrgID: strings.TrimSpace(input.OrgID), APIKey: old.APIKey}
	if input.APIKey != nil {
		c.APIKey = strings.TrimSpace(*input.APIKey)
	}
	if c.Name == "" || len(c.Name) > 100 {
		return c, fmt.Errorf("informe um nome de até 100 caracteres para a conta")
	}
	return c, c.Validate()
}
func (s *Service) getConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	c, err := LoadConfig(r.Context(), s.DB, r.PathValue("accountId"))
	if err != nil {
		http.Error(w, "conta Pangolin não encontrada", 404)
		return
	}
	WriteJSON(w, c)
}
func (s *Service) putConfig(w http.ResponseWriter, r *http.Request) {
	s.Mutex.Lock()
	defer s.Mutex.Unlock()
	var input configRequest
	if err := Decode(w, r, &input); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	old, err := LoadConfig(r.Context(), s.DB, r.PathValue("accountId"))
	if err != nil {
		http.Error(w, "conta Pangolin não encontrada", 404)
		return
	}
	c, err := input.config(old)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	sites, err := ManagedSites(r.Context(), s.DB, c.ID)
	if err != nil {
		http.Error(w, "não foi possível verificar os conectores", 500)
		return
	}
	if len(sites) > 0 && (c.APIURL != old.APIURL || c.OrgID != old.OrgID || c.Endpoint != old.Endpoint) {
		http.Error(w, "remova os sites geridos antes de mudar o servidor ou a organização; nome e chave podem ser trocados", 409)
		return
	}
	if err = saveConfig(r.Context(), s.DB, c); err != nil {
		http.Error(w, "não foi possível guardar a conta", 500)
		return
	}
	s.Record(r, "pangolin_config_changed", 0)
	w.WriteHeader(204)
}
func (s *Service) test(w http.ResponseWriter, r *http.Request, c *api.Client) error {
	sites, err := c.Sites(r.Context())
	if err != nil {
		return err
	}
	domains, err := c.Domains(r.Context())
	if err != nil {
		return err
	}
	WriteJSON(w, map[string]any{"connected": true, "siteCount": len(sites), "domainCount": len(domains), "message": "Autenticação e listagens de sites/domínios confirmadas. A consulta global de nomes gratuitos depende das rotas disponibilizadas pelo Cloud."})
	return nil
}

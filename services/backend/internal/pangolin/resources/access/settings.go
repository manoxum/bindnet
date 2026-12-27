package access

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"bindnet/backend/internal/pangolin/accounts"
	"bindnet/backend/internal/pangolin/api"
	"bindnet/backend/internal/pangolin/domains"
	"bindnet/backend/internal/pangolin/publication"
)

func (s *Service) managedResource(r *http.Request, c *api.Client) (int, error) {
	id, err := accounts.PathID(r)
	if err != nil {
		return 0, err
	}
	ids, err := s.ResourceIDs(r.Context(), c.Config.ID)
	if err != nil {
		return 0, fmt.Errorf("não foi possível consultar os recursos geridos")
	}
	if _, ok := ids[id]; !ok {
		return 0, fmt.Errorf("recurso não gerido por esta conta Bindnet")
	}
	return id, nil
}

func (s *Service) getResourceSettings(w http.ResponseWriter, r *http.Request, c *api.Client) error {
	id, err := s.managedResource(r, c)
	if err != nil {
		http.Error(w, err.Error(), 403)
		return nil
	}
	var remote map[string]json.RawMessage
	if err = c.Call(r.Context(), "GET", "/public-resource/"+strconv.Itoa(id), nil, &remote); err != nil {
		return err
	}
	result := map[string]any{}
	for key := range settingValidators {
		if value, ok := remote[key]; ok {
			result[key] = value
		}
	}
	for _, key := range []string{"resourceId", "fullDomain", "mode", "enabled", "setHostHeader", "tlsServerName", "resourcePolicyId", "passwordEnabled", "pincodeEnabled", "headerAuthEnabled", "mtlsEnabled", "emailWhitelistEnabled"} {
		if value, ok := remote[key]; ok {
			result[key] = value
		}
	}
	// Segredos de PIN, senha e autenticação de cabeçalho nunca voltam na leitura.
	accounts.WriteJSON(w, result)
	return nil
}
func (s *Service) updateResourceSettings(w http.ResponseWriter, r *http.Request, c *api.Client) error {
	id, err := s.managedResource(r, c)
	if err != nil {
		http.Error(w, err.Error(), 403)
		return nil
	}
	var values map[string]json.RawMessage
	if err = accounts.Decode(w, r, &values); err != nil {
		http.Error(w, err.Error(), 400)
		return nil
	}
	if len(values) == 0 {
		http.Error(w, "informe ao menos uma configuração", 400)
		return nil
	}
	for key, value := range values {
		validate, ok := settingValidators[key]
		if !ok {
			http.Error(w, "configuração não permitida: "+key, 400)
			return nil
		}
		if err = validate(value); err != nil {
			http.Error(w, key+": "+err.Error(), 400)
			return nil
		}
	}
	if _, domainChanged := values["domainId"]; domainChanged {
		var domain, subdomain string
		_ = json.Unmarshal(values["domainId"], &domain)
		_ = json.Unmarshal(values["subdomain"], &subdomain)
		if err = domains.ValidateDomain(r.Context(), c, publication.ResourceRequest{Mode: "http", DomainID: domain, Subdomain: subdomain}); err != nil {
			http.Error(w, err.Error(), 400)
			return nil
		}
	} else if _, changed := values["subdomain"]; changed {
		http.Error(w, "envie também domainId ao alterar o subdomínio", 400)
		return nil
	}
	if err = c.Call(r.Context(), "POST", "/public-resource/"+strconv.Itoa(id), values, nil); err != nil {
		return err
	}
	s.Record(r, "pangolin_resource_settings_changed", id)
	w.WriteHeader(204)
	return nil
}

package destinations

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"bindnet/backend/internal/pangolin/accounts"
	"bindnet/backend/internal/pangolin/api"
)

// MeshGateway e o lado da malha que o recurso escolhido passa a servir (ver
// services/backend/internal/meshtunnel/gateway_service.go).
type MeshGateway interface {
	GatewayDomain() string
	SetGateway(ctx context.Context, accountID string, resourceID int, publicURL string) error
	ClearGateway(ctx context.Context) error
}

// SetMeshGateway liga o servico do gateway da malha (montado depois das
// rotas Pangolin em cmd/backend/main.go).
func (s *Service) SetMeshGateway(gateway MeshGateway) { s.meshGateway = gateway }

// useAsMeshGateway faz de um recurso HTTP gerido a entrada publica deste
// Bindnet na malha: ativa primeiro o site do gateway no nginx e so depois
// aponta o recurso para ele (Host/SNI GatewayDomain, HTTPS no nginx local).
// Os vizinhos acedem sem login, por isso um recurso com SSO e recusado.
func (s *Service) useAsMeshGateway(w http.ResponseWriter, r *http.Request, c *api.Client) error {
	if s.meshGateway == nil {
		http.Error(w, "gateway da malha indisponível neste backend", 503)
		return nil
	}
	id, err := accounts.PathID(r)
	if err != nil {
		return err
	}
	ids, err := s.ResourceIDs(r.Context(), c.Config.ID)
	if err != nil {
		return fmt.Errorf("não foi possível consultar os recursos geridos")
	}
	if _, ok := ids[id]; !ok {
		http.Error(w, "recurso não gerido por esta conta Bindnet", 403)
		return nil
	}
	var remote api.Resource
	if err = c.Call(r.Context(), "GET", "/public-resource/"+strconv.Itoa(id), nil, &remote); err != nil {
		return err
	}
	domain := strings.ToLower(strings.TrimSpace(remote.FullDomain))
	switch {
	case remote.Mode != "http" || domain == "":
		http.Error(w, "escolha um recurso HTTP com domínio público", 400)
		return nil
	case remote.SSO:
		http.Error(w, "desative a autenticação (SSO) deste recurso no Pangolin: os Bindnets vizinhos acedem sem login", 409)
		return nil
	}
	if err = s.meshGateway.SetGateway(r.Context(), c.Config.ID, id, "https://"+domain); err != nil {
		http.Error(w, err.Error(), 409)
		return nil
	}
	if err = s.retarget(r, c, id, s.meshGateway.GatewayDomain(), "https"); err != nil {
		// Sem o recurso a entregar no gateway, nao o anuncia aos vizinhos.
		_ = s.meshGateway.ClearGateway(context.WithoutCancel(r.Context()))
		if writeRequestError(w, err) {
			return nil
		}
		return err
	}
	s.Record(r, "mesh_gateway_selected", id)
	accounts.WriteJSON(w, map[string]any{"accountId": c.Config.ID, "resourceId": id, "publicUrl": "https://" + domain})
	return nil
}

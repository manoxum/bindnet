// Package pangolin e a fachada dos tuneis Pangolin: contas (accounts), API
// remota (api), dominios publicos (domains), pedidos de publicacao
// (publication), recursos (resources) e sites com os seus conectores (sites).
package pangolin

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/pangolin/accounts"
	"bindnet/backend/internal/pangolin/domains"
	"bindnet/backend/internal/pangolin/resources"
	"bindnet/backend/internal/pangolin/resources/access"
	"bindnet/backend/internal/pangolin/resources/destinations"
	"bindnet/backend/internal/pangolin/resources/previews"
	"bindnet/backend/internal/pangolin/sites"
	"bindnet/backend/internal/pangolin/sites/connectors"
	"bindnet/backend/internal/workerapi"
)

// service e o que o arranque do backend ainda precisa de ligar aos tuneis.
type service struct {
	connectors   *connectors.Service
	destinations *destinations.Service
}

// SetMeshGateway liga o servico do gateway da malha (montado depois das
// rotas Pangolin em cmd/backend/main.go).
func (s *service) SetMeshGateway(gateway destinations.MeshGateway) {
	s.destinations.SetMeshGateway(gateway)
}

// StartConnectorReconciliationLoop recupera conectores no arranque e após falhas.
func (s *service) StartConnectorReconciliationLoop(ctx context.Context) {
	s.connectors.StartConnectorReconciliationLoop(ctx)
}

func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, aud *audit.Client) *service {
	base := accounts.New(db, worker, admin, aud)
	connectors, destinations := connectors.New(base), destinations.New(base)
	previews := previews.New(base)
	resources := resources.New(base, previews)
	base.RegisterRoutes(mux)
	sites.New(base, connectors, resources).RegisterRoutes(mux)
	connectors.RegisterRoutes(mux)
	domains.New(base).RegisterRoutes(mux)
	resources.RegisterRoutes(mux)
	access.New(base).RegisterRoutes(mux)
	destinations.RegisterRoutes(mux)
	previews.RegisterRoutes(mux)
	if db != nil {
		go previews.RunExpiryLoop(context.Background(), time.Minute)
	}
	return &service{connectors: connectors, destinations: destinations}
}

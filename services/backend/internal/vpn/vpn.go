// Package vpn liga o painel ao vpn-egress (perfis, tuneis, provedores) e
// decide que clientes do hotspot saem por que tunel. Nao importa o pacote
// hotspot: o ciclo de reconciliacao dele chama o gancho deste pacote. As
// politicas, a persistencia, o cliente do vpn-egress e o encaminhamento estao
// nos subpacotes; aqui ficam as rotas e a fachada.
package vpn

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/vpn/egress"
	"bindnet/backend/internal/vpn/policies"
	"bindnet/backend/internal/vpn/steering"
	"bindnet/backend/internal/vpn/store"
	"bindnet/backend/internal/workerapi"
)

// Tipos usados por quem liga a VPN (cmd/backend, mobilevpn).
type (
	Policy         = policies.Policy
	DynamicProfile = policies.DynamicProfile
	Egress         = egress.Client
	LiveClient     = steering.LiveClient
	Steerer        = steering.Steerer
)

// MobileUpgrade e o protocolo do canal de pacotes dos celulares.
const MobileUpgrade = egress.MobileUpgrade

// NewEgress cria o cliente da API privada do vpn-egress.
func NewEgress(origin, token string) *Egress { return egress.New(origin, token) }

// NewSteerer cria o encaminhador dos clientes do hotspot com VPN.
func NewSteerer(db *sql.DB, client *Egress, worker *workerapi.Client, gateway string) *Steerer {
	return steering.NewSteerer(db, client, worker, gateway)
}

// ListDynamic devolve os perfis dinamicos por nome.
func ListDynamic(ctx context.Context, db *sql.DB) (map[string]DynamicProfile, []DynamicProfile, error) {
	return store.ListDynamic(ctx, db)
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

type routes struct {
	admin  *auth.Administrator
	db     *sql.DB
	egress *egress.Client
	steer  *steering.Steerer
	aud    *audit.Client
}

// RegisterRoutes expoe /api/vpn/*: o catalogo, perfis e tuneis passam ao
// vpn-egress por uma lista FECHADA de rotas (nunca um proxy generico), e a
// politica do hotspot vive no Postgres.
func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, egress *egress.Client, steer *steering.Steerer, aud *audit.Client) {
	r := &routes{admin: admin, db: db, egress: egress, steer: steer, aud: aud}
	r.registerProxy(mux)
	r.registerPolicy(mux)
	r.registerDynamic(mux)
	r.registerUse(mux)
	r.registerJantit(mux)
}

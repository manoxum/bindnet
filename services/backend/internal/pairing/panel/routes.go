package panel

import (
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/pairing/engine"
	"bindnet/backend/internal/pairing/meshssh"
	"bindnet/backend/internal/pairing/mobile"
)

type recorder func(r *http.Request, event, id string)

// RegisterRoutes regista a API do painel (com sessao) e a API entre nos
// (publica, em /api/mesh/pairing/*, tambem servida pelo gateway em
// /_bindnet/pairing/*).
func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, e *engine.Engine, aud *audit.Client) {
	record := func(r *http.Request, event, id string) {
		user, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), event, user, map[string]any{"section": "mesh-pairing", "id": id})
	}
	meshssh.RegisterRoutes(mux, admin, e.SSH, aud)
	mobile.RegisterRoutes(mux, admin, e.Phones)
	mobile.RegisterSearchRoutes(mux, admin, e.Phones, aud)
	registerPairingRoutes(mux, admin, e, record)
	registerChannelRoutes(mux, admin, e, record)
	registerEndRoutes(mux, admin, e, record)
	e.RegisterPeerRoutes(mux)
}

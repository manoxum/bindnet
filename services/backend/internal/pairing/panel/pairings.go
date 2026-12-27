package panel

import (
	"encoding/json"
	"net/http"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/pairing/engine"
	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/respond"
)

func registerPairingRoutes(mux *http.ServeMux, admin *auth.Administrator, e *engine.Engine, record recorder) {
	mux.HandleFunc("GET /api/mesh/pairings", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		views, err := e.Node.List(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		respond.JSON(w, http.StatusOK, views)
	}))
	mux.HandleFunc("POST /api/mesh/pairings", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Address  string   `json:"address"`
			Channels []string `json:"channels"`
			model.Terms
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&input); err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		p, err := e.Actions.Issue(r.Context(), input.Address, input.Channels, input.Terms)
		if err != nil {
			respond.Error(w, err)
			return
		}
		record(r, "mesh_pairing_requested", p.ID)
		respond.JSON(w, http.StatusCreated, p.Public(p.CreatedAt))
	}))
	mux.HandleFunc("POST /api/mesh/pairings/{id}/accept", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var terms model.Terms
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&terms); err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		p, err := e.Actions.Accept(r.Context(), r.PathValue("id"), terms)
		if err != nil {
			respond.Error(w, err)
			return
		}
		record(r, "mesh_pairing_accepted", p.ID)
		respond.JSON(w, http.StatusOK, p.Public(p.UpdatedAt))
	}))
}

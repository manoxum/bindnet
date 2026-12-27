package panel

import (
	"net/http"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/pairing/engine"
	"bindnet/backend/internal/pairing/respond"
)

func registerEndRoutes(mux *http.ServeMux, admin *auth.Administrator, e *engine.Engine, record recorder) {
	mux.HandleFunc("POST /api/mesh/pairings/{id}/end", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		p, err := e.Actions.End(r.Context(), r.PathValue("id"))
		if err != nil {
			respond.Error(w, err)
			return
		}
		record(r, "mesh_pairing_ended_"+p.State, p.ID)
		respond.JSON(w, http.StatusOK, p.Public(p.UpdatedAt))
	}))
	mux.HandleFunc("DELETE /api/mesh/pairings/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		if err := e.Actions.Forget(r.Context(), r.PathValue("id")); err != nil {
			respond.Error(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
}

package panel

import (
	"encoding/json"
	"net/http"
	"time"

	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/pairing/engine"
	"bindnet/backend/internal/pairing/respond"
)

func registerChannelRoutes(mux *http.ServeMux, admin *auth.Administrator, e *engine.Engine, record recorder) {
	mux.HandleFunc("PUT /api/mesh/pairings/{id}/offer", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Services []string `json:"services"`
			Reshare  []string `json:"reshare"`
			All      bool     `json:"all"`
			// ExpiresAt: validade so dos servicos; vazio = sem prazo proprio.
			ExpiresAt *time.Time `json:"offerExpiresAt"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&input); err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		p, err := e.Actions.UpdateOffer(r.Context(), r.PathValue("id"), input.Services, input.Reshare, input.All, input.ExpiresAt)
		if err != nil {
			respond.Error(w, err)
			return
		}
		record(r, "mesh_pairing_offer_updated", p.ID)
		respond.JSON(w, http.StatusOK, p.Public(p.UpdatedAt))
	}))
	mux.HandleFunc("POST /api/mesh/pairings/{id}/channels", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Address string `json:"address"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&input); err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		p, err := e.Actions.AddChannel(r.Context(), r.PathValue("id"), input.Address)
		if err != nil {
			respond.Error(w, err)
			return
		}
		record(r, "mesh_pairing_channel_added", p.ID)
		respond.JSON(w, http.StatusOK, p.Public(p.UpdatedAt))
	}))
	mux.HandleFunc("GET /api/mesh/pairings/{id}/channels/status", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		statuses, err := e.Actions.ProbeChannels(r.Context(), r.PathValue("id"))
		if err != nil {
			respond.Error(w, err)
			return
		}
		respond.JSON(w, http.StatusOK, statuses)
	}))
	mux.HandleFunc("DELETE /api/mesh/pairings/{id}/channels", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		p, err := e.Actions.RemoveChannel(r.Context(), r.PathValue("id"), r.URL.Query().Get("address"))
		if err != nil {
			respond.Error(w, err)
			return
		}
		record(r, "mesh_pairing_channel_removed", p.ID)
		respond.JSON(w, http.StatusOK, p.Public(p.UpdatedAt))
	}))
}

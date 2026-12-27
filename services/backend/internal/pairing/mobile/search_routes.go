package mobile

import (
	"encoding/json"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/respond"
)

// RegisterSearchRoutes regista a busca e o pedido feitos no painel.
func RegisterSearchRoutes(mux *http.ServeMux, admin *auth.Administrator, s *Phones, aud *audit.Client) {
	mux.HandleFunc("POST /api/mesh/mobile-phones/search", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		phones, err := s.SearchPhones(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		respond.JSON(w, http.StatusOK, phones)
	}))
	mux.HandleFunc("POST /api/mesh/mobile-phones", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Address     string `json:"address"`
			Fingerprint string `json:"fingerprint"`
			model.Terms
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&input); err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		p, err := s.IssueToPhone(r.Context(), input.Address, input.Fingerprint, input.Terms)
		if err != nil {
			respond.Error(w, err)
			return
		}
		user, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), "mesh_pairing_requested", user, map[string]any{"section": "mesh-pairing", "id": p.ID, "mobile": true})
		respond.JSON(w, http.StatusCreated, p.Public(p.CreatedAt))
	}))
}

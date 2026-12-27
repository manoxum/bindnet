package remotecontrol

import (
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
)

// registerVault e a API das senhas centrais (so com sessao).
func registerVault(mux *http.ServeMux, admin *auth.Administrator, s *Service, aud *audit.Client) {
	record := func(r *http.Request, event, id string) {
		user, _ := auth.SessionUser(r, admin)
		aud.Record(r.Context(), event, user, map[string]any{"section": "remote-control", "password": id})
	}
	mux.HandleFunc("GET /api/remote-control/passwords", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		all, err := s.ListPasswords(r.Context())
		reply(w, all, err)
	}))
	save := auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var input PasswordInput
		if !decode(w, r, &input) {
			return
		}
		saved, err := s.SavePassword(r.Context(), r.PathValue("id"), input)
		if err == nil {
			record(r, "remote_control_password_saved", saved.ID)
		}
		reply(w, saved, err)
	})
	mux.HandleFunc("POST /api/remote-control/passwords", save)
	mux.HandleFunc("PUT /api/remote-control/passwords/{id}", save)
	mux.HandleFunc("DELETE /api/remote-control/passwords/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		err := s.DeletePassword(r.Context(), id)
		if err == nil {
			record(r, "remote_control_password_deleted", id)
		}
		reply(w, map[string]bool{"ok": true}, err)
	}))
}

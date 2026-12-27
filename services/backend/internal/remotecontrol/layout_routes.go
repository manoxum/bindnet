package remotecontrol

import (
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
)

// registerLayout grava a celula (e o interruptor) de um no num tipo de sessao.
func registerLayout(mux *http.ServeMux, admin *auth.Administrator, s *Service, aud *audit.Client) {
	mux.HandleFunc("PUT /api/"+s.kind.api+"/nodes/{id}", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var layout Layout
		if !decode(w, r, &layout) {
			return
		}
		node, err := s.SetLayout(r.Context(), r.PathValue("id"), layout)
		if err == nil {
			user, _ := auth.SessionUser(r, admin)
			aud.Record(r.Context(), s.kind.table+"_layout", user, map[string]any{"section": s.kind.api, "id": node.ID, "mode": node.Mode, "enabled": node.Enabled})
		}
		reply(w, node, err)
	}))
}

// registerScreens grava a disposicao dos monitores deste computador.
func registerScreens(mux *http.ServeMux, admin *auth.Administrator, s *Service, aud *audit.Client) {
	mux.HandleFunc("PUT /api/remote-control/screens", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var screens Screens
		if !decode(w, r, &screens) {
			return
		}
		err := s.SetHomeScreens(r.Context(), screens)
		if err == nil {
			user, _ := auth.SessionUser(r, admin)
			aud.Record(r.Context(), "remote_control_screens", user, map[string]any{"section": "remote-control", "screens": len(screens)})
		}
		reply(w, screens, err)
	}))
}

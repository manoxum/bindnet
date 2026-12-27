package mobilevpn

import (
	"encoding/json"
	"net/http"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/vpn"
)

// RegisterRoutes liga a API do celular (assinada) e a do painel (sessao).
func RegisterRoutes(mux *http.ServeMux, admin *auth.Administrator, s *Service, aud *audit.Client) {
	s.registerPhone(mux)
	mux.HandleFunc("GET /api/mesh/pairings/{id}/vpn", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		grant, err := loadGrant(r.Context(), s.db, r.PathValue("id"))
		s.answer(w, grant, err)
	}))
	mux.HandleFunc("PUT /api/mesh/pairings/{id}/vpn", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Allow  bool        `json:"allow"`
			Policy *vpn.Policy `json:"policy"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&input) != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		id := r.PathValue("id")
		if p, live := s.pairings.MobileLive(r.Context(), id); !live && (input.Allow || p.ID == "") {
			http.Error(w, "este celular não está emparelhado (ou a malha está desligada)", http.StatusConflict)
			return
		}
		grant, err := s.Decide(r.Context(), id, input.Allow, input.Policy)
		if err == nil {
			user, _ := auth.SessionUser(r, admin)
			aud.Record(r.Context(), "mobile_vpn_decided", user, map[string]any{"section": "mesh-pairing", "id": id, "allow": input.Allow})
		}
		s.answer(w, grant, err)
	}))
}

func (s *Service) answer(w http.ResponseWriter, grant Grant, err error) {
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	grant.Connected = s.connected(grant.PairingID)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(grant)
}

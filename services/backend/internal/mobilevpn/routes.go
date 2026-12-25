package mobilevpn

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"

	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/pairing"
	"bindnet/backend/internal/vpn"
)

// phoneView e o que o celular sabe da sua permissao.
type phoneView struct {
	State string `json:"state"`
	// Choose: o celular pode escolher o pais.
	Choose    bool     `json:"choose"`
	Country   string   `json:"country"`
	Countries []string `json:"countries"`
}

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

func (s *Service) registerPhone(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/mesh/pairing/{id}/vpn/grant", func(w http.ResponseWriter, r *http.Request) {
		p, ok := s.signed(w, r, nil)
		if !ok {
			return
		}
		grant, err := loadGrant(r.Context(), s.db, p.ID)
		s.answerPhone(w, r, p, grant, err)
	})
	mux.HandleFunc("POST /api/mesh/pairing/{id}/vpn/request", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<10))
		if err != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		p, ok := s.signed(w, r, body)
		if !ok {
			return
		}
		var input struct {
			Country string `json:"country"`
		}
		if json.Unmarshal(body, &input) != nil {
			http.Error(w, "corpo inválido", http.StatusBadRequest)
			return
		}
		grant, err := s.Request(r.Context(), p, input.Country)
		s.answerPhone(w, r, p, grant, err)
	})
	mux.HandleFunc("GET /api/mesh/pairing/{id}/vpn", func(w http.ResponseWriter, r *http.Request) {
		p, ok := s.signed(w, r, nil)
		if !ok {
			return
		}
		if !strings.EqualFold(r.Header.Get("Upgrade"), vpn.MobileUpgrade) {
			http.Error(w, "pedido inválido", http.StatusBadRequest)
			return
		}
		grant, err := loadGrant(r.Context(), s.db, p.ID)
		if err != nil || grant.State != StateAllowed {
			http.Error(w, "o dono ainda não permitiu a VPN a este celular", http.StatusForbidden)
			return
		}
		policy, err := egressPolicy(r.Context(), s.db, grant)
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		upstream, err := s.egress.DialMobile(r.Context(), policy)
		if err != nil {
			log.Printf("[backend] vpn do celular %s: %v", p.PeerName, err)
			http.Error(w, "o serviço de VPN do servidor não está disponível", http.StatusBadGateway)
			return
		}
		s.relay(w, p, upstream)
	})
}

func (s *Service) signed(w http.ResponseWriter, r *http.Request, body []byte) (pairing.Pairing, bool) {
	p, err := s.pairings.SignedMobile(r, r.PathValue("id"), body)
	switch {
	case err == nil:
		return p, true
	case errors.Is(err, pairing.ErrMeshOff):
		http.Error(w, err.Error(), http.StatusForbidden)
	default:
		http.Error(w, "pedido não autorizado", http.StatusUnauthorized)
	}
	return p, false
}

func (s *Service) answerPhone(w http.ResponseWriter, r *http.Request, p pairing.Pairing, grant Grant, err error) {
	switch {
	case errors.Is(err, errTooSoon):
		http.Error(w, err.Error(), http.StatusTooManyRequests)
		return
	case err != nil:
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	view := phoneView{State: grant.State, Choose: grant.Policy == nil, Country: grant.Country, Countries: []string{}}
	var overview struct {
		Countries []struct {
			Code string `json:"code"`
		} `json:"countries"`
	}
	// Sem o vpn-egress a lista fica vazia: o celular ainda pode pedir «automático».
	if s.egress.Call(r.Context(), http.MethodGet, "/vpn/overview", nil, &overview) == nil {
		for _, country := range overview.Countries {
			view.Countries = append(view.Countries, country.Code)
		}
	}
	pairing.WriteSigned(w, r, p, view)
}

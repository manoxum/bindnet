// Package broker exposes authenticated VPN transport and profile management.
package broker

import (
	"bindnet/vpn-egress/internal/broker/vpn"
	"bindnet/vpn-egress/internal/profiles"
	"crypto/subtle"
	"net/http"
	"strings"
)

type Service struct {
	token string
	vpn   http.Handler
	extra map[string]http.Handler // rotas autenticadas fora de /vpn (ex.: /vpn/clients)
}

// Handle regista uma rota exata, autenticada com o mesmo Bearer.
func (s *Service) Handle(path string, handler http.Handler) { s.extra[path] = handler }

func New(gate vpn.Gate, token string) *Service {
	var store *profiles.Store
	if owner, ok := gate.(interface{ ProfileStore() *profiles.Store }); ok {
		store = owner.ProfileStore()
	}
	return &Service{token: token, vpn: vpn.New(gate, store), extra: map[string]http.Handler{}}
}

func (s *Service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/health" && r.Method == "GET" {
		w.WriteHeader(200)
		return
	}
	provided := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if s.token == "" || subtle.ConstantTimeCompare([]byte(provided), []byte(s.token)) != 1 {
		w.Header().Set("X-VPN-Egress-Error", "auth")
		http.Error(w, "unauthorized", 401)
		return
	}
	// Keep the diagnostic alias while consumers migrate to /vpn/status.
	if r.URL.Path == "/status" && r.Method == "GET" {
		r = r.Clone(r.Context())
		target := *r.URL
		target.Path = "/vpn/status"
		r.URL = &target
	}
	if handler := s.extra[r.URL.Path]; handler != nil {
		handler.ServeHTTP(w, r)
		return
	}
	s.vpn.ServeHTTP(w, r)
}

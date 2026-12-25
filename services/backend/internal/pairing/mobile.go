package pairing

import (
	"context"
	"encoding/json"
	"net"
	"net/http"

	"bindnet/backend/internal/auth"
)

// Celular (app Android): um no que so consome. Pede o emparelhamento como
// qualquer Bindnet (POST /inbox com mobile=true), mas nao recebe ligacoes: a
// aceitacao fica guardada e ele le-a aqui; depois assina os pedidos (status,
// /discover/routes) e envia o token do emparelhamento como os outros nos.

// Invite e o que o painel poe no QR para o app saber onde pedir.
type Invite struct {
	Version      int      `json:"v"`
	NodeName     string   `json:"name"`
	Fingerprint  string   `json:"fingerprint"`
	Gateway      string   `json:"gateway,omitempty"`
	Channels     []string `json:"channels"`
	DiscoverPort string   `json:"discoverPort"`
}

// Invite devolve os dados de convite deste Bindnet. Os canais seguem mesmo
// com a localizacao desligada: o convite e um ato explicito do dono.
func (s *Service) Invite(ctx context.Context) (Invite, error) {
	me, err := s.identity(ctx)
	if err != nil {
		return Invite{}, err
	}
	invite := Invite{Version: 1, NodeName: me.NodeName, Fingerprint: me.Fingerprint, Gateway: me.Gateway, DiscoverPort: me.DiscoverPort, Channels: []string{}}
	if info, ok := lookupHost(ctx, ""); ok {
		for _, address := range info.Addresses {
			invite.Channels = append(invite.Channels, net.JoinHostPort(address, me.DiscoverPort))
		}
		invite.Channels = cleanChannels(invite.Channels)
	}
	return invite, nil
}

// mobileAcceptReply e a resposta a GET /{id}/accept: o estado e, quando o
// pedido ja foi aceite, a aceitacao (chave publica, CA, oferta, canais).
type mobileAcceptReply struct {
	State  string         `json:"state"`
	Accept *acceptMessage `json:"accept,omitempty"`
}

// mobileAccept responde ao celular que espera a decisao do dono. So os
// emparelhamentos de celular respondem; o id (UUID que so os dois conhecem)
// e o segredo, como na recusa/cancelamento dos pendentes.
func (s *Service) mobileAccept(ctx context.Context, id string) (mobileAcceptReply, int) {
	p, err := getPairing(ctx, s.db, id)
	if err != nil || !p.Mobile {
		return mobileAcceptReply{}, http.StatusNotFound
	}
	reply := mobileAcceptReply{State: p.State}
	if p.State == StateActive && p.MobileAccept != "" {
		var message acceptMessage
		if json.Unmarshal([]byte(p.MobileAccept), &message) != nil {
			return mobileAcceptReply{}, http.StatusInternalServerError
		}
		reply.Accept = &message
	}
	return reply, http.StatusOK
}

// consumeOnly tira do pedido de um celular o que ele nao pode cumprir: nao
// serve nomes nem tem canais para ser contactado.
func consumeOnly(m *requestMessage) {
	m.OfferEnabled, m.OfferServices, m.OfferReshare = false, []string{}, []string{}
	m.Gateway, m.Channels = "", nil
}

// registerMobileRoutes regista o convite (QR) e os servicos a libertar.
func registerMobileRoutes(mux *http.ServeMux, admin *auth.Administrator, s *Service) {
	mux.HandleFunc("GET /api/mesh/mobile-services", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		names, err := s.resolvable(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, names)
	}))
	mux.HandleFunc("GET /api/mesh/mobile-invite", auth.RequireSession(admin, func(w http.ResponseWriter, r *http.Request) {
		invite, err := s.Invite(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		writeJSON(w, http.StatusOK, invite)
	}))
}

// registerMobilePeerRoutes regista o que o celular chama sem sessao.
func registerMobilePeerRoutes(mux *http.ServeMux, s *Service) {
	registerMobileCertificateRoute(mux, s)
	// O celular (que nao recebe ligacoes) le aqui a decisao do dono.
	mux.HandleFunc("GET /api/mesh/pairing/{id}/accept", func(w http.ResponseWriter, r *http.Request) {
		reply, status := s.mobileAccept(r.Context(), r.PathValue("id"))
		if status != http.StatusOK {
			http.Error(w, "emparelhamento desconhecido", status)
			return
		}
		writeJSON(w, http.StatusOK, reply)
	})
}

package mobile

import (
	"context"
	"net"
	"net/http"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/netaddr"
	"bindnet/backend/internal/pairing/protocol"
)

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
func (s *Phones) Invite(ctx context.Context) (Invite, error) {
	me, err := s.Identity(ctx)
	if err != nil {
		return Invite{}, err
	}
	invite := Invite{Version: 1, NodeName: me.NodeName, Fingerprint: me.Fingerprint, Gateway: me.Gateway, DiscoverPort: me.DiscoverPort, Channels: []string{}}
	if info, ok := netaddr.LookupHost(ctx, ""); ok {
		for _, address := range info.Addresses {
			invite.Channels = append(invite.Channels, net.JoinHostPort(address, me.DiscoverPort))
		}
		invite.Channels = netaddr.Clean(invite.Channels)
	}
	return invite, nil
}

// SignedMobile confere um pedido assinado vindo de um celular emparelhado e
// devolve o emparelhamento dele, vivo e com o envio da malha ligado.
func (s *Phones) SignedMobile(r *http.Request, id string, body []byte) (model.Pairing, error) {
	p, err := s.LiveByID(r.Context(), id)
	if err != nil || !p.Mobile || !protocol.Verified(r, p, body) {
		return model.Pairing{}, model.ErrNotLive
	}
	if !s.MeshMode(r.Context()).CanSend() {
		return model.Pairing{}, model.ErrMeshOff
	}
	return p, nil
}

// MobileLive diz se o celular continua emparelhado e servido por este no.
func (s *Phones) MobileLive(ctx context.Context, id string) (model.Pairing, bool) {
	p, err := s.LiveByID(ctx, id)
	return p, err == nil && p.Mobile && s.MeshMode(ctx).CanSend()
}

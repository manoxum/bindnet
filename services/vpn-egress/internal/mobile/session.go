package mobile

import (
	"bindnet/vpn-egress/internal/selection"
	"context"
	"errors"
	"net/netip"
)

type session struct {
	address netip.Addr
	policy  selection.Policy
	out     chan []byte // molduras a enviar; cheia = pacote perdido, como numa rede
	status  string
}

// push nunca bloqueia: atrasar aqui parava todos os celulares.
func (s *session) push(frame []byte) {
	select {
	case s.out <- frame:
	default:
	}
}

func (r *Router) join(ctx context.Context, policy selection.Policy) (*session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.device == nil {
		device, err := r.open(ctx)
		if err != nil {
			return nil, err
		}
		r.device = device
		go r.deliver(device)
	}
	address := netip.MustParsePrefix(network).Addr().Next()
	for range 253 {
		address = address.Next()
		if r.sessions[address] == nil {
			s := &session{address: address, policy: policy, out: make(chan []byte, 512)}
			r.sessions[address] = s
			r.signal()
			return s, nil
		}
	}
	return nil, errors.New("celulares a mais ligados à VPN")
}

func (r *Router) leave(s *session) {
	r.mu.Lock()
	delete(r.sessions, s.address)
	r.mu.Unlock()
	r.signal()
}

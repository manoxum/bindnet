package remotecontrol

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"time"

	"bindnet/backend/internal/pairing"
)

// message e o que os dois nos trocam em POST /{id}/control (assinado). Mode e
// sempre visto de quem envia.
type message struct {
	Action  string `json:"action"` // request | accept | end
	GrantID string `json:"grantId"`
	Terms
	// Proof so vai num pedido com senha; um Bindnet antigo ignora-a.
	Proof string `json:"proof,omitempty"`
}

// accepted e a resposta a um pedido com a senha certa.
type accepted struct {
	Accepted bool `json:"accepted"`
	Terms
}

var errTooOld = errors.New("o outro Bindnet ainda não tem esta sessão; atualize-o")

func (s *Service) send(ctx context.Context, p pairing.Pairing, m message, out ...*accepted) error {
	var reply any
	if len(out) > 0 {
		reply = out[0]
	}
	err := s.peers.CallPeer(ctx, p, http.MethodPost, "/"+p.ID+"/"+s.kind.peer, m, reply)
	if pairing.PeerStatus(err) == http.StatusNotFound {
		return errTooOld
	}
	return err
}

func newGrantID() string {
	raw := make([]byte, 16)
	_, _ = rand.Read(raw)
	return hex.EncodeToString(raw)
}

// Request pede o controle. Com o emparelhamento ainda por aceitar fica
// planeado; a um celular vale logo, porque so o dono deste computador decide.
// Com a senha certa do outro computador fica ativo sem ninguem aceitar.
func (s *Service) Request(ctx context.Context, id string, terms Terms, password ...string) (Node, error) {
	terms = s.kind.adjust(terms)
	if err := terms.validate(); err != nil {
		return Node{}, err
	}
	e, err := s.find(ctx, id)
	if err != nil {
		return Node{}, err
	}
	now := time.Now()
	switch state := newNode(e.pairing, e.grant, now).State; {
	case state == StateActive:
		return Node{}, errors.New("já há uma sessão ativa de " + s.kind.label + "; encerre-a primeiro")
	case state == StatePendingIn:
		return Node{}, errors.New("este nó já pediu esta sessão: responda a esse pedido")
	}
	grantID, next := newGrantID(), StatePendingOut
	secret := ""
	if len(password) > 0 && !e.pairing.Mobile && s.kind == Control {
		secret = password[0]
	}
	switch {
	case secret == "":
	case terms.Mode != ModeSend:
		return Node{}, errors.New("a senha só dá acesso para controlar o outro computador")
	case !e.pairing.Live(now):
		return Node{}, errors.New("o emparelhamento ainda não foi aceite: a senha não chega para isso")
	}
	switch {
	case e.pairing.State == pairing.StatePendingOut:
		next = StatePlanned
	case !e.pairing.Live(now):
		return Node{}, pairing.ErrNotLive
	case e.pairing.Mobile:
		next = StateActive
	default:
		m, answer := message{Action: "request", GrantID: grantID, Terms: terms}, &accepted{}
		if secret != "" {
			m.Proof = proofOf(accessKey(secret, e.pairing.ID), grantID)
		}
		if err := s.send(ctx, e.pairing, m, answer); err != nil {
			return Node{}, err
		}
		if answer.Accepted {
			// O outro pode ter dado menos (sem ecra).
			if given := s.kind.adjust(answer.Terms.reversed()); given.validate() == nil && given.within(terms) {
				terms, next = given, StateActive
			}
		}
	}
	return s.update(ctx, id, func(_ pairing.Pairing, g *Grant) error {
		g.ID = grantID
		if next == StateActive {
			g.activate(terms, "right", time.Now())
			return nil
		}
		g.State, g.Terms, g.ExpiresAt, g.Notice, g.Enabled = next, terms, nil, false, false
		return nil
	})
}

// Accept aceita o pedido recebido; os termos so podem estreita-lo.
func (s *Service) Accept(ctx context.Context, id string, terms Terms) (Node, error) {
	terms = s.kind.adjust(terms)
	e, err := s.find(ctx, id)
	if err != nil {
		return Node{}, err
	}
	switch {
	case terms.validate() != nil:
		return Node{}, terms.validate()
	case e.grant.State != StatePendingIn || !e.pairing.Live(time.Now()):
		return Node{}, errors.New("já não há pedido de controle deste nó")
	case !terms.within(e.grant.Terms):
		return Node{}, errors.New("só pode aceitar o que foi pedido, ou menos")
	}
	if !e.pairing.Mobile {
		answer := message{Action: "accept", GrantID: e.grant.ID, Terms: terms}
		if err := s.send(ctx, e.pairing, answer); err != nil {
			return Node{}, err
		}
	}
	return s.update(ctx, id, func(_ pairing.Pairing, g *Grant) error {
		if g.ID != e.grant.ID || g.State != StatePendingIn {
			return errChanged
		}
		g.activate(terms, "left", time.Now())
		return nil
	})
}

// End recusa, cancela ou encerra. Vale logo deste lado; se o aviso nao chegar
// ao outro, o ciclo repete-o.
func (s *Service) End(ctx context.Context, id string) (Node, error) {
	var ended message
	var p pairing.Pairing
	node, err := s.update(ctx, id, func(current pairing.Pairing, g *Grant) error {
		p, ended = current, message{Action: "end", GrantID: g.ID}
		g.Notice = !p.Mobile && (g.State == StatePendingIn || g.State == StatePendingOut || g.State == StateActive)
		g.State, g.Enabled = endedState(g.State), false
		return nil
	})
	if err == nil && ended.GrantID != "" && !p.Mobile {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			s.sendEnd(ctx, p, ended)
		}()
	}
	return node, err
}

func endedState(state string) string {
	switch state {
	case StatePendingIn, StateDeclined:
		return StateDeclined
	case StateNone, StatePlanned:
		return StateNone
	}
	return StateEnded
}

func (s *Service) sendEnd(ctx context.Context, p pairing.Pairing, m message) {
	if err := s.send(ctx, p, m); err != nil && pairing.PeerStatus(err) == 0 && !errors.Is(err, errTooOld) {
		return
	}
	_, _ = s.update(ctx, p.ID, func(_ pairing.Pairing, g *Grant) error {
		if g.ID != m.GrantID {
			return errChanged
		}
		g.Notice = false
		return nil
	})
}

// RunLoop envia os pedidos planeados quando o emparelhamento e aceite e repete
// os avisos de fim que nao chegaram.
func (s *Service) RunLoop(ctx context.Context, interval time.Duration) {
	for {
		s.settle(ctx)
		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
		}
	}
}

func (s *Service) settle(ctx context.Context) {
	entries, err := s.load(ctx)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.pairing.Live(time.Now()) {
			continue
		}
		callCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
		switch {
		case e.grant.State == StatePlanned:
			if _, err := s.Request(callCtx, e.pairing.ID, e.grant.Terms); errors.Is(err, errTooOld) {
				_, _ = s.End(callCtx, e.pairing.ID)
				s.peers.Notify("Sessão não pedida: "+s.kind.label, e.pairing.PeerName+": "+err.Error()+".", false)
			}
		case e.grant.Notice:
			s.sendEnd(callCtx, e.pairing, message{Action: "end", GrantID: e.grant.ID})
		}
		cancel()
	}
}

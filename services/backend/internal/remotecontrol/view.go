package remotecontrol

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

func (s *Service) viewTurn(id string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.views[id]
}

// OpenView pede ao programa deste computador que mostre o ecra do outro no.
func (s *Service) OpenView(ctx context.Context, id string) (Node, error) {
	nodes, err := s.AgentNodes(ctx)
	if err != nil {
		return Node{}, err
	}
	for _, node := range nodes {
		if node.ID != id || node.Mode == ModeReceive || node.Mode == "" || !node.Screen {
			continue
		}
		if s.Status() == nil {
			return Node{}, errors.New("abra o programa Bindnet neste computador e entre na sessão")
		}
		s.mu.Lock()
		s.views[id]++
		s.mu.Unlock()
		s.wake()
		return node.Node, nil
	}
	return Node{}, errors.New("o acordo de controle com este nó não inclui ver o ecrã")
}

// Project pede ao programa deste computador que use o outro no como monitor.
func (s *Service) Project(ctx context.Context, id string) (Node, error) {
	node, err := s.display.find(ctx, id)
	if err != nil {
		return Node{}, err
	}
	shown := newNode(node.pairing, node.grant, time.Now())
	if shown.State != StateActive || shown.Mode == ModeReceive {
		return Node{}, errors.New("não há uma sessão de ecrã externo para projetar neste nó")
	}
	if s.Status() == nil {
		return Node{}, errors.New("abra o programa Bindnet neste computador e entre na sessão")
	}
	s.display.mu.Lock()
	s.display.views[id]++
	s.display.mu.Unlock()
	s.wake()
	return shown, nil
}

// SetStatus guarda o que o agente ve (canais, latencias, avisos) para o painel.
func (s *Service) SetStatus(status json.RawMessage) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status, s.seenAt = status, time.Now()
}

// Status devolve o ultimo estado do agente; nil se nao estiver aberto.
func (s *Service) Status() json.RawMessage {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status == nil || time.Since(s.seenAt) > agentGone {
		return nil
	}
	return s.status
}

// phoneViewOf mostra o acordo do lado do celular.
func phoneViewOf(e entry) phoneView {
	node := newNode(e.pairing, e.grant, time.Now())
	view := phoneView{State: node.State, GrantID: node.Grant.ID, Terms: node.Terms.reversed()}
	switch node.State {
	case StatePendingIn:
		view.State = StatePendingOut
	case StatePendingOut:
		view.State = StatePendingIn
	}
	if node.ExpiresAt != nil {
		view.ExpiresAt = node.ExpiresAt.Unix()
	}
	return view
}

package remotecontrol

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"
)

const (
	// agentWait e quanto um pedido do agente espera por uma mudanca.
	agentWait = 20 * time.Second
	// agentRecheck apanha o que muda sem passar por aqui: validades, canais e o
	// fim do emparelhamento.
	agentRecheck = 2 * time.Second
	// agentGone: sem noticias ha mais do que isto, o agente nao esta aberto.
	agentGone = 30 * time.Second
)

func (s *Service) wake() {
	s.mu.Lock()
	defer s.mu.Unlock()
	close(s.changed)
	s.changed = make(chan struct{})
}

// AgentNodes lista so os nos com acordo valido agora.
func (s *Service) AgentNodes(ctx context.Context) ([]AgentNode, error) {
	entries, err := s.load(ctx)
	nodes, now := []AgentNode{}, time.Now()
	for _, e := range entries {
		if node := newNode(e.pairing, e.grant, now); node.State == StateActive && e.pairing.SharedKey != "" {
			nodes = append(nodes, newAgentNode(e.pairing, node, s.viewTurn(node.ID)))
		}
	}
	return nodes, err
}

func tagOf(nodes []AgentNode) string {
	raw, _ := json.Marshal(nodes)
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:8])
}

// WaitAgentNodes responde logo se a lista ja nao e a que o agente tem (tag), ou
// espera por uma mudanca: ligar e desligar no painel vale na hora.
func (s *Service) WaitAgentNodes(ctx context.Context, tag string) ([]byte, error) {
	deadline := time.Now().Add(agentWait)
	for {
		s.mu.Lock()
		changed := s.changed
		s.mu.Unlock()
		nodes, err := s.AgentNodes(ctx)
		if err != nil {
			return nil, err
		}
		if current := tagOf(nodes); current != tag || !time.Now().Before(deadline) {
			return json.Marshal(map[string]any{"tag": current, "nodes": nodes})
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-changed:
		case <-time.After(agentRecheck):
		}
	}
}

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
		if node.ID != id || node.Mode == ModeReceive || !node.Screen {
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

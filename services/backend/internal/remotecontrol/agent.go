package remotecontrol

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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
	close(s.changed)
	s.changed = make(chan struct{})
	s.mu.Unlock()
	if s.onWake != nil {
		s.onWake()
	}
}

// AgentNodes lista so os nos com alguma sessao valida agora.
func (s *Service) AgentNodes(ctx context.Context) ([]AgentNode, error) {
	entries, err := s.load(ctx)
	if err != nil {
		return []AgentNode{}, err
	}
	displays, err := s.display.load(ctx)
	nodes, now := []AgentNode{}, time.Now()
	for i, e := range entries {
		if e.pairing.SharedKey == "" {
			continue
		}
		var display entry
		if i < len(displays) && displays[i].pairing.ID == e.pairing.ID {
			display = displays[i]
		}
		if node, ok := agentNode(e, display, now); ok {
			node.View, node.Project = s.viewTurn(node.ID), s.display.viewTurn(node.ID)
			nodes = append(nodes, node)
		}
	}
	fill(pointers(nodes, func(n *AgentNode) *Node { return &n.Node }))
	return nodes, err
}

// agentNode junta o controle e o ecra externo de um no. So com ecra externo o
// acordo de controle fica vazio: o no nao mexe em nada.
func agentNode(control, display entry, now time.Time) (AgentNode, bool) {
	p := control.pairing
	node, shown := newNode(p, control.grant, now), newNode(p, display.grant, now)
	mode := ""
	if display.pairing.ID != "" && shown.State == StateActive {
		mode = shown.Mode
	}
	if node.State != StateActive {
		if mode == "" {
			return AgentNode{}, false
		}
		node = Node{ID: p.ID, Name: p.PeerName, Mobile: p.Mobile, Grant: Grant{ID: shown.Grant.ID, State: StateActive, ExpiresAt: shown.ExpiresAt}}
	}
	out := newAgentNode(p, node, 0)
	out.Display = mode
	if mode != "" {
		out.MonitorSide = display.grant.Side
	}
	return out, true
}

func tagOf(nodes []AgentNode, screens Screens) string {
	raw, _ := json.Marshal([]any{nodes, screens})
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
		screens, err := s.HomeScreens(ctx)
		if err != nil {
			return nil, err
		}
		if current := tagOf(nodes, screens); current != tag || !time.Now().Before(deadline) {
			return json.Marshal(map[string]any{"tag": current, "nodes": nodes, "screens": screens})
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-changed:
		case <-time.After(agentRecheck):
		}
	}
}

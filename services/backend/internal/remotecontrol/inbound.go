package remotecontrol

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"time"

	"bindnet/backend/internal/pairing"
)

var grantPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

// refusal e uma recusa ao outro no, com o estado HTTP.
type refusal struct {
	status int
	reason string
}

func (r refusal) Error() string { return r.reason }

// receive trata uma mensagem ja autenticada do outro no.
func (s *Service) receive(ctx context.Context, p pairing.Pairing, m message) (accepted, error) {
	given := accepted{}
	if !grantPattern.MatchString(m.GrantID) {
		return given, refusal{http.StatusBadRequest, "pedido de controle inválido"}
	}
	terms := m.Terms.reversed()
	if m.Action != "end" && terms.validate() != nil {
		return given, refusal{http.StatusBadRequest, "termos do controle inválidos"}
	}
	unlocked := m.Action == "request" && m.Proof != ""
	if unlocked {
		if terms.Mode != ModeReceive {
			return given, refusal{http.StatusBadRequest, "a senha só dá acesso para controlar este computador"}
		}
		screen, err := s.checkPassword(ctx, p, m.GrantID, m.Proof)
		if err != nil {
			return given, err
		}
		terms.Screen = terms.Screen && screen
	}
	stale := refusal{http.StatusConflict, "este pedido de controle já não vale"}
	title, text := "", ""
	_, err := s.update(ctx, p.ID, func(_ pairing.Pairing, g *Grant) error {
		switch m.Action {
		case "request":
			// Um pedido com senha repetido (ou reenviado por outro) nao reabre o que acabou.
			if unlocked && g.ID == m.GrantID {
				if g.State != StateActive {
					return stale
				}
				given = accepted{true, g.Terms}
				return nil
			}
			// Quem pede de novo ja nao tem o acordo anterior: substitui-o.
			if g.State == StatePendingOut && g.ID != m.GrantID {
				return refusal{http.StatusConflict, "há um pedido de controle no sentido contrário por responder"}
			}
			g.ID, g.State, g.Terms, g.ExpiresAt, g.Notice, g.Enabled = m.GrantID, StatePendingIn, terms, nil, false, false
			title, text = "🖱️ Pedido de controle remoto", p.PeerName+" "+wish(terms.Mode)+"."
			if unlocked {
				g.activate(terms, "left", time.Now())
				given = accepted{true, g.Terms}
				title, text = "🖱️ Acesso remoto com senha", p.PeerName+" passou a controlar este computador com a senha."
			}
		case "accept":
			if g.State == StateActive && g.ID == m.GrantID {
				return nil // resposta repetida
			}
			if g.State != StatePendingOut || g.ID != m.GrantID || !terms.within(g.Terms) {
				return stale
			}
			g.activate(terms, "right", time.Now())
			title, text = "🖱️ Controle remoto ativo", p.PeerName+" aceitou o controle remoto."
		case "end":
			if g.ID != m.GrantID {
				return stale
			}
			if g.State == StatePendingOut {
				title, text = "🖱️ Controle remoto recusado", p.PeerName+" recusou o pedido."
				g.State = StateDeclined
			} else if g.State == StatePendingIn || g.State == StateActive {
				title, text = "🖱️ Controle remoto encerrado", p.PeerName+" encerrou o controle remoto."
				g.State = StateEnded
			}
			g.Enabled, g.Notice = false, false
		default:
			return refusal{http.StatusBadRequest, "ação de controle desconhecida"}
		}
		return nil
	})
	if err == nil && title != "" {
		s.peers.Notify(title, text, m.Action == "request")
	}
	return given, err
}

func wish(mode string) string {
	switch mode {
	case ModeReceive:
		return "quer controlar o rato e o teclado deste computador"
	case ModeSend:
		return "oferece-lhe o controle do rato e do teclado dele"
	}
	return "quer partilhar o rato e o teclado nos dois sentidos"
}

func statusOf(err error) int {
	var refused refusal
	switch {
	case errors.As(err, &refused):
		return refused.status
	case errors.Is(err, pairing.ErrNotFound):
		return http.StatusNotFound
	}
	return http.StatusBadRequest
}

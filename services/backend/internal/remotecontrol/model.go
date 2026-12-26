// Package remotecontrol guarda o emparelhamento de controle: quem pode usar o
// rato e o teclado de quem, por quanto tempo, e em que borda do ecra fica cada
// no. E um acordo proprio por cima de um no ja emparelhado: acabar com ele nao
// toca nos servicos nem nos ficheiros. Quem captura e injeta e o programa de
// computador: aqui nunca passam teclas nem movimentos (SoT/remote-control.md).
package remotecontrol

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net"
	"regexp"
	"slices"
	"strings"
	"time"

	"bindnet/backend/internal/pairing"
)

// Sentidos, vistos deste no.
const (
	ModeReceive = "receive" // o outro controla este
	ModeSend    = "send"    // este controla o outro
	ModeBoth    = "both"
)

// Estados do emparelhamento de controle.
const (
	StateNone       = "none"
	StatePlanned    = "planned" // pedir assim que o emparelhamento for aceite
	StatePendingOut = "pending_out"
	StatePendingIn  = "pending_in"
	StateActive     = "active"
	StateDeclined   = "declined"
	StateEnded      = "ended"
)

const (
	maxMinutes  = 366 * 24 * 60
	maxPosition = 100
)

// Terms e o que se acorda. Minutes conta a partir da aceitacao, em cada relogio
// (0 = enquanto durar o emparelhamento).
type Terms struct {
	Mode    string `json:"mode"`
	Minutes int    `json:"minutes"`
	// Screen: quem controla tambem ve o ecra e ouve o som.
	Screen bool `json:"screen"`
}

// reversed sao os mesmos termos vistos do outro lado.
func (t Terms) reversed() Terms {
	switch t.Mode {
	case ModeReceive:
		t.Mode = ModeSend
	case ModeSend:
		t.Mode = ModeReceive
	}
	return t
}

func (t Terms) validate() error {
	if !slices.Contains([]string{ModeReceive, ModeSend, ModeBoth}, t.Mode) {
		return errors.New("sentido do controle inválido")
	}
	if t.Minutes < 0 || t.Minutes > maxMinutes {
		return errors.New("validade inválida")
	}
	return nil
}

// within diz se t so estreita o que foi pedido.
func (t Terms) within(asked Terms) bool {
	mode := t.Mode == asked.Mode || asked.Mode == ModeBoth
	return mode && (asked.Screen || !t.Screen) && (asked.Minutes == 0 || (t.Minutes > 0 && t.Minutes <= asked.Minutes))
}

func (t Terms) expiry(now time.Time) *time.Time {
	if t.Minutes == 0 {
		return nil
	}
	at := now.Add(time.Duration(t.Minutes) * time.Minute)
	return &at
}

// Layout e o que quem controla muda quando quiser, sem perguntar ao outro.
type Layout struct {
	Enabled   bool   `json:"enabled"`
	Side      string `json:"side"`
	Position  int    `json:"position"`
	Clipboard bool   `json:"clipboard"`
	ADBSerial string `json:"adbSerial"`
}

var serialPattern = regexp.MustCompile(`^[A-Za-z0-9._:\-]{0,128}$`)

func (l Layout) validate() error {
	switch {
	case !slices.Contains([]string{"", "left", "right", "top", "bottom"}, l.Side):
		return errors.New("borda inválida")
	case l.Position < 0 || l.Position > maxPosition:
		return errors.New("posição inválida")
	// Vai para a linha de comandos do adb: nunca pode parecer uma opcao.
	case !serialPattern.MatchString(l.ADBSerial) || strings.HasPrefix(l.ADBSerial, "-"):
		return errors.New("dispositivo adb inválido")
	}
	return nil
}

// Grant e o emparelhamento de controle com um no.
type Grant struct {
	ID    string `json:"-"`
	State string `json:"state"`
	Terms
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
	Notice    bool       `json:"-"`
	Layout
}

func newGrant() Grant { return Grant{State: StateNone, Layout: Layout{Clipboard: true}} }

// activate liga o controle logo que ha acordo; side e a borda se ainda nao
// houver uma escolhida.
func (g *Grant) activate(terms Terms, side string, now time.Time) {
	g.State, g.Terms, g.ExpiresAt, g.Notice = StateActive, terms, terms.expiry(now), false
	g.Enabled = terms.Mode != ModeReceive
	if g.Side == "" && g.Enabled {
		g.Side = side
	}
}

// Node e um no emparelhado com o seu controle.
type Node struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Mobile bool   `json:"mobile"`
	Grant
	// Password: este no tem senha para controlar este computador; PasswordScreen:
	// com ela tambem ve o ecra.
	Password       bool `json:"password"`
	PasswordScreen bool `json:"passwordScreen"`
}

func newNode(p pairing.Pairing, g Grant, now time.Time) Node {
	if until := p.EffectiveExpiry(); g.State == StateActive && until != nil && (g.ExpiresAt == nil || until.Before(*g.ExpiresAt)) {
		g.ExpiresAt = until
	}
	if g.State == StateActive && (!p.Live(now) || (g.ExpiresAt != nil && !now.Before(*g.ExpiresAt))) {
		g.State = StateEnded
	}
	return Node{ID: p.ID, Name: p.PeerName, Mobile: p.Mobile, Grant: g}
}

// AgentNode acrescenta o que o programa de computador precisa para se ligar.
type AgentNode struct {
	Node
	Key    string   `json:"key"`
	Issuer bool     `json:"issuer"`
	Hosts  []string `json:"hosts"`
	// View cresce a cada «Ver ecrã» no painel: o agente abre entao a janela.
	View int `json:"view"`
}

func newAgentNode(p pairing.Pairing, n Node, view int) AgentNode {
	return AgentNode{Node: n, Key: controlKey(p.SharedKey, n.Grant.ID), Issuer: p.Role == pairing.RoleIssuer, Hosts: hosts(p), View: view}
}

// controlKey deriva a chave de um acordo: quem a tiver nao assina pedidos do
// emparelhamento, e deixa de servir quando o acordo acaba.
func controlKey(shared, grant string) string {
	key, _ := hex.DecodeString(shared)
	h := hmac.New(sha256.New, key)
	h.Write([]byte("bindnet-control-v1:" + grant))
	return hex.EncodeToString(h.Sum(nil))
}

// hosts sao os enderecos de rede do outro no; o gateway fica de fora, porque
// o controle vai sempre direto.
func hosts(p pairing.Pairing) []string {
	found := []string{}
	for _, channel := range slices.Concat(p.Channels, p.ManualChannels) {
		host, _, err := net.SplitHostPort(channel)
		if err == nil && !strings.Contains(channel, "://") && !slices.Contains(found, host) {
			found = append(found, host)
		}
	}
	return found
}

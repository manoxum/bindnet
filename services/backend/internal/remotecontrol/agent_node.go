package remotecontrol

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net"
	"slices"
	"strings"

	"bindnet/backend/internal/pairing"
)

// AgentNode acrescenta o que o programa de computador precisa para se ligar.
type AgentNode struct {
	Node
	Key    string   `json:"key"`
	Issuer bool     `json:"issuer"`
	Hosts  []string `json:"hosts"`
	// View cresce a cada «Ver ecrã» no painel: o agente abre entao a janela.
	View int `json:"view"`
	// Display e o sentido do ecra externo ("" = sem sessao); Project cresce a
	// cada «Projetar»: o agente abre entao o monitor extra.
	Display string `json:"display"`
	Project int    `json:"project"`
	// MonitorSide e o lado deste ecra onde o monitor extra deve ficar.
	MonitorSide string `json:"monitorSide"`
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

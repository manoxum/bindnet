package records

import (
	"time"
)

// SSHPeer e a configuracao de SSH de um emparelhamento: o que ESTE no oferece
// ao outro (Offer, Trusted, Target) e a porta local que liga ao SSH do outro.
type SSHPeer struct {
	PairingID string `json:"pairingId"`
	// Offer: o outro pode pedir ligacoes ao SSH deste computador.
	Offer bool `json:"offer"`
	// Trusted: no de confianca, as ligacoes dele passam sem aprovacao.
	Trusted bool `json:"trusted"`
	// Target: onde esta o sshd deste computador (host:porta).
	Target string `json:"target"`
	// ForwardPort: porta local (127.0.0.1) que liga ao SSH do outro; 0 = fechada.
	ForwardPort int `json:"forwardPort"`
	// Listening: a porta local esta mesmo aberta agora.
	Listening bool `json:"listening"`
	// Conta dedicada do outro no neste gateway: Username entra no gateway SSH do
	// Bindnet; HostUser e StartDir dizem com que privilegios (utilizador do host e
	// pasta inicial) a sessao corre. A senha so existe em hash.
	Username     string `json:"username"`
	HostUser     string `json:"hostUser"`
	StartDir     string `json:"startDir"`
	HasPassword  bool   `json:"hasPassword"`
	PasswordHash string `json:"-"`
}

// SSHRequest e um pedido de ligacao SSH recebido do outro no.
type SSHRequest struct {
	ID        int64      `json:"id"`
	PairingID string     `json:"pairingId"`
	PeerName  string     `json:"peerName"`
	State     string     `json:"state"` // pending | approved | denied | expired | closed | failed
	DecidedBy string     `json:"decidedBy"`
	CreatedAt time.Time  `json:"createdAt"`
	DecidedAt *time.Time `json:"decidedAt,omitempty"`
}

const DefaultTarget = "10.91.0.1:22"

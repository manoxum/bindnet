package model

import (
	"time"
)

// Estados de um emparelhamento do ponto de vista deste no.
const (
	StatePendingOut      = "pending_out"
	StatePendingIn       = "pending_in"
	StateActive          = "active"
	StateDeclinedLocal   = "declined_local"
	StateDeclinedRemote  = "declined_remote"
	StateCancelledLocal  = "cancelled_local"
	StateCancelledRemote = "cancelled_remote"
	StateRevokedLocal    = "revoked_local"
	StateRevokedRemote   = "revoked_remote"
	RoleIssuer           = "issuer"
	RoleReceiver         = "receiver"
)

// Pairing e um emparelhamento visto por este no. Offer* e o que este no
// oferece ao outro; PeerOffer* o que o outro oferece a este.
type Pairing struct {
	ID              string   `json:"id"`
	Role            string   `json:"role"`
	State           string   `json:"state"`
	PeerFingerprint string   `json:"peerFingerprint"`
	PeerName        string   `json:"peerName"`
	Channels        []string `json:"channels"`
	// ManualChannels sao os canais acrescentados a mao («reforco de canal»):
	// a sincronizacao nao os substitui.
	ManualChannels    []string `json:"manualChannels"`
	PeerGateway       string   `json:"peerGateway,omitempty"`
	PeerCA            string   `json:"-"`
	PrivateKey        string   `json:"-"`
	PublicKey         string   `json:"-"`
	PeerPublicKey     string   `json:"-"`
	SharedKey         string   `json:"-"`
	OfferEnabled      bool     `json:"offerEnabled"`
	OfferServices     []string `json:"offerServices"`
	PeerOfferEnabled  bool     `json:"peerOfferEnabled"`
	PeerOfferServices []string `json:"peerOfferServices"`
	// OfferReshare: servicos da oferta que o outro pode repartilhar a terceiros;
	// PeerOfferReshare: o que o outro me deixa repartilhar.
	OfferReshare     []string `json:"offerReshare"`
	PeerOfferReshare []string `json:"peerOfferReshare"`
	// OfferExpiresAt e a validade propria do que este no oferece (sessao de
	// servicos); nil = enquanto durar o emparelhamento.
	OfferExpiresAt *time.Time `json:"offerExpiresAt,omitempty"`
	ExpiresAt      *time.Time `json:"expiresAt,omitempty"`
	PeerExpiresAt  *time.Time `json:"peerExpiresAt,omitempty"`
	LastContactAt  *time.Time `json:"lastContactAt,omitempty"`
	LastError      string     `json:"lastError,omitempty"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
	// Mobile marca um no Android (app movel): so consome servicos, nao recebe
	// ligacoes, por isso a aceitacao nao lhe e enviada - fica em MobileAccept
	// (JSON da aceitacao) ate ele a ler em GET /{id}/accept.
	Mobile bool `json:"mobile"`
	// OfferAll (so celulares): o celular usa tudo o que este computador
	// resolve, incluindo o que aparecer depois; OfferServices fica vazia.
	OfferAll     bool   `json:"offerAll"`
	MobileAccept string `json:"-"`
}

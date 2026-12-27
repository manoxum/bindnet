package pairing

import (
	"strings"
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

// EffectiveExpiry e a validade que vale: a menor das duas (nil = sem prazo).
func (p Pairing) EffectiveExpiry() *time.Time {
	switch {
	case p.ExpiresAt == nil:
		return p.PeerExpiresAt
	case p.PeerExpiresAt == nil || p.ExpiresAt.Before(*p.PeerExpiresAt):
		return p.ExpiresAt
	default:
		return p.PeerExpiresAt
	}
}

// Live informa se o emparelhamento esta ativo e dentro da validade.
func (p Pairing) Live(now time.Time) bool {
	expiry := p.EffectiveExpiry()
	return p.State == StateActive && (expiry == nil || now.Before(*expiry))
}

// Status e o estado a mostrar: "expired" quando ativo mas fora de prazo.
func (p Pairing) Status(now time.Time) string {
	if p.State == StateActive && !p.Live(now) {
		return "expired"
	}
	return p.State
}

// expireOffer retira a oferta cuja validade passou, sem tocar no resto do
// emparelhamento.
func (p *Pairing) expireOffer(now time.Time) {
	if p.State != StateActive || p.OfferExpiresAt == nil || now.Before(*p.OfferExpiresAt) {
		return
	}
	p.OfferEnabled, p.OfferAll, p.OfferServices, p.OfferReshare = false, false, []string{}, []string{}
}

// Offers informa se este no oferece name ao outro (nome exposto ou dentro
// de um nome exposto, para exposicoes de zona).
func (p Pairing) Offers(name string) bool {
	if !p.OfferEnabled {
		return false
	}
	return coveredBy(name, p.OfferServices)
}

func coveredBy(name string, services []string) bool {
	name = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(name), "."))
	for _, service := range services {
		if name == service || strings.HasSuffix(name, "."+service) {
			return true
		}
	}
	return false
}

// Public e a vista mostrada no painel (estado real, prazo efetivo, codigo).
type Public struct {
	Pairing
	Status           string     `json:"status"`
	EffectiveExpires *time.Time `json:"effectiveExpiresAt,omitempty"`
	VerificationCode string     `json:"verificationCode,omitempty"`
}

func (p Pairing) Public(now time.Time) Public {
	view := Public{Pairing: p, Status: p.Status(now), EffectiveExpires: p.EffectiveExpiry()}
	if p.PublicKey != "" && p.PeerPublicKey != "" {
		view.VerificationCode = VerificationCode(p.PublicKey, p.PeerPublicKey)
	}
	if view.Channels == nil {
		view.Channels = []string{}
	}
	if view.OfferReshare == nil {
		view.OfferReshare = []string{}
	}
	if view.PeerOfferReshare == nil {
		view.PeerOfferReshare = []string{}
	}
	if view.ManualChannels == nil {
		view.ManualChannels = []string{}
	}
	return view
}

// PeerOffers informa se o outro no oferece name a este (nome oferecido ou
// dentro de um nome oferecido).
func PeerOffers(p Pairing, name string) bool {
	return p.PeerOfferEnabled && coveredBy(name, p.PeerOfferServices)
}

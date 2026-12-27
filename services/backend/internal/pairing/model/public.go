package model

import (
	"time"

	"bindnet/backend/internal/pairing/signing"
)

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
		view.VerificationCode = signing.VerificationCode(p.PublicKey, p.PeerPublicKey)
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

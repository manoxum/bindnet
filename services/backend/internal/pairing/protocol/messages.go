package protocol

import (
	"time"
)

// requestMessage e o pedido de emparelhamento (emissor -> recetor).
// Consume diz se o emissor quer usar os servicos do recetor.
type RequestMessage struct {
	ID            string     `json:"id"`
	Fingerprint   string     `json:"fingerprint"`
	NodeName      string     `json:"nodeName"`
	Gateway       string     `json:"gateway,omitempty"`
	DiscoverPort  string     `json:"discoverPort"`
	Channels      []string   `json:"channels,omitempty"`
	PublicKey     string     `json:"publicKey"`
	CA            string     `json:"ca"`
	OfferEnabled  bool       `json:"offerEnabled"`
	OfferServices []string   `json:"offerServices"`
	OfferReshare  []string   `json:"offerReshare,omitempty"`
	Consume       bool       `json:"consume"`
	ExpiresAt     *time.Time `json:"expiresAt,omitempty"`
	// Mobile: o emissor e o app Android, que nao recebe ligacoes; a aceitacao
	// fica guardada aqui para ele a ler (GET /{id}/accept).
	Mobile bool `json:"mobile,omitempty"`
}

// acceptMessage e a resposta do recetor que aceitou (assinada com a chave
// partilhada, derivada da PublicKey que vem nela).
type AcceptMessage struct {
	Fingerprint   string     `json:"fingerprint"`
	NodeName      string     `json:"nodeName"`
	Gateway       string     `json:"gateway,omitempty"`
	Channels      []string   `json:"channels,omitempty"`
	PublicKey     string     `json:"publicKey"`
	CA            string     `json:"ca"`
	OfferEnabled  bool       `json:"offerEnabled"`
	OfferServices []string   `json:"offerServices"`
	OfferReshare  []string   `json:"offerReshare,omitempty"`
	Consume       bool       `json:"consume"`
	ExpiresAt     *time.Time `json:"expiresAt,omitempty"`
}

// identityMessage identifica o recetor na resposta ao pedido.
type IdentityMessage struct {
	Fingerprint string `json:"fingerprint"`
	NodeName    string `json:"nodeName"`
}

// statusMessage e o estado do emparelhamento visto pelo outro lado.
type StatusMessage struct {
	State         string     `json:"state"`
	Fingerprint   string     `json:"fingerprint,omitempty"`
	OfferEnabled  bool       `json:"offerEnabled,omitempty"`
	OfferServices []string   `json:"offerServices,omitempty"`
	OfferReshare  []string   `json:"offerReshare,omitempty"`
	ExpiresAt     *time.Time `json:"expiresAt,omitempty"`
	Gateway       string     `json:"gateway,omitempty"`
	// Channels e CA so seguem em respostas assinadas (pedido verificado):
	// depois de aceite, e a forma de os dois lados atualizarem os canais.
	Channels []string `json:"channels,omitempty"`
	CA       string   `json:"ca,omitempty"`
	// Authenticated diz que a resposta veio com assinatura valida (so o
	// cliente o preenche).
	Authenticated bool `json:"-"`
}

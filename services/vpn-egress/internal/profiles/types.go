// Package profiles owns private, validated user OpenVPN uploads.
package profiles

import (
	"bindnet/vpn-egress/internal/vpngate"
	"time"
)

type Metadata struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Country        string `json:"country"`
	Provider       string `json:"provider"`
	HasCredentials bool   `json:"hasCredentials"`
	// Test e o resultado do ultimo teste de ligacao (nil = nunca testado).
	Test *Test `json:"test,omitempty"`
	// ExpiresAt e o fim de validade da conta por tras do perfil (contas gratuitas
	// como a do VPN Jantit); depois disso o perfil e removido sozinho. Nil = sem fim.
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
}

// Test e o veredicto de um teste de ligacao real do perfil.
type Test struct {
	CheckedAt time.Time `json:"checkedAt"`
	Healthy   bool      `json:"healthy"`
	Error     string    `json:"error,omitempty"`
}

type Upload struct {
	Name     string `json:"name"`
	Country  string `json:"country"`
	Profile  string `json:"profile"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	// ExpiresAt (opcional) agenda a remocao automatica do perfil.
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
}

type saved struct {
	Metadata Metadata
	Server   vpngate.Server
}

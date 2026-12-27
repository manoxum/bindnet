// Package store guarda no Postgres a configuracao da VPN do hotspot, as
// politicas por dispositivo e os perfis dinamicos.
package store

import (
	"context"
	"database/sql"
	"fmt"
	"net/netip"

	"bindnet/backend/internal/vpn/policies"
)

// Settings e a configuracao unica da VPN do hotspot (tabela vpn_settings, id=1).
type Settings struct {
	Enabled       bool            `json:"enabled"`
	DefaultPolicy policies.Policy `json:"defaultPolicy"`
	DNS           string          `json:"dns"`
}

func (s Settings) Validate() (Settings, error) {
	policy, err := s.DefaultPolicy.Normalize()
	if err != nil {
		return s, err
	}
	s.DefaultPolicy = policy
	ip, err := netip.ParseAddr(s.DNS)
	if err != nil || !ip.Is4() || ip.IsPrivate() || ip.IsLoopback() || ip.IsUnspecified() {
		return s, fmt.Errorf("o DNS do tunel precisa de ser um IPv4 publico")
	}
	return s, nil
}

func LoadSettings(ctx context.Context, db *sql.DB) (Settings, error) {
	var s Settings
	var raw string
	err := db.QueryRowContext(ctx, `SELECT enabled, default_policy, dns FROM vpn_settings WHERE id = 1`).Scan(&s.Enabled, &raw, &s.DNS)
	if err == sql.ErrNoRows {
		return Settings{DefaultPolicy: policies.Policy{Mode: "direct"}, DNS: "1.1.1.1"}, nil
	}
	s.DefaultPolicy = policies.Parse(raw)
	return s, err
}

func SaveSettings(ctx context.Context, db *sql.DB, s Settings) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO vpn_settings (id, enabled, default_policy, dns, updated_at) VALUES (1, $1, $2, $3, CURRENT_TIMESTAMP)
		ON CONFLICT (id) DO UPDATE SET enabled = EXCLUDED.enabled, default_policy = EXCLUDED.default_policy,
			dns = EXCLUDED.dns, updated_at = CURRENT_TIMESTAMP`, s.Enabled, policies.Encode(s.DefaultPolicy), s.DNS)
	return err
}

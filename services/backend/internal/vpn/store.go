package vpn

import (
	"context"
	"database/sql"
	"fmt"
	"net/netip"
)

// Settings e a configuracao unica da VPN do hotspot (tabela vpn_settings, id=1).
type Settings struct {
	Enabled       bool   `json:"enabled"`
	DefaultPolicy Policy `json:"defaultPolicy"`
	DNS           string `json:"dns"`
}

func (s Settings) validate() (Settings, error) {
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
		return Settings{DefaultPolicy: Policy{Mode: "direct"}, DNS: "1.1.1.1"}, nil
	}
	s.DefaultPolicy = parsePolicy(raw)
	return s, err
}

func saveSettings(ctx context.Context, db *sql.DB, s Settings) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO vpn_settings (id, enabled, default_policy, dns, updated_at) VALUES (1, $1, $2, $3, CURRENT_TIMESTAMP)
		ON CONFLICT (id) DO UPDATE SET enabled = EXCLUDED.enabled, default_policy = EXCLUDED.default_policy,
			dns = EXCLUDED.dns, updated_at = CURRENT_TIMESTAMP`, s.Enabled, encodePolicy(s.DefaultPolicy), s.DNS)
	return err
}

// DeviceOverrides devolve a politica propria de cada MAC (sobrepoe o padrao).
func DeviceOverrides(ctx context.Context, db *sql.DB) (map[string]Policy, error) {
	rows, err := db.QueryContext(ctx, `SELECT mac, policy FROM hotspot_device_vpn`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]Policy{}
	for rows.Next() {
		var mac, raw string
		if err := rows.Scan(&mac, &raw); err != nil {
			return nil, err
		}
		out[mac] = parsePolicy(raw)
	}
	return out, rows.Err()
}

func saveOverride(ctx context.Context, db *sql.DB, mac string, p Policy) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO hotspot_device_vpn (mac, policy, updated_at) VALUES ($1, $2, CURRENT_TIMESTAMP)
		ON CONFLICT (mac) DO UPDATE SET policy = EXCLUDED.policy, updated_at = CURRENT_TIMESTAMP`, mac, encodePolicy(p))
	return err
}

func deleteOverride(ctx context.Context, db *sql.DB, mac string) error {
	_, err := db.ExecContext(ctx, `DELETE FROM hotspot_device_vpn WHERE mac = $1`, mac)
	return err
}

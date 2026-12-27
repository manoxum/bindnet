package peers

import (
	"context"
	"database/sql"
	"sort"
	"strings"
)

func LocalFingerprint(ctx context.Context, db *sql.DB) (string, error) {
	var fingerprint string
	err := db.QueryRowContext(ctx, `SELECT fingerprint FROM discover_node_identity WHERE id = 1`).Scan(&fingerprint)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return fingerprint, err
}

func replaceDiscoveredPeers(ctx context.Context, db *sql.DB, peers []discoveredPeer) error {
	if _, err := db.ExecContext(ctx, `DELETE FROM discover_peers`); err != nil {
		return err
	}
	for _, peer := range peers {
		if strings.TrimSpace(peer.Address) == "" {
			continue
		}
		if _, err := db.ExecContext(ctx, `
			INSERT INTO discover_peers (address, node_name, fingerprint, domains, gateway, version, min_compatible, source, last_seen_at)
			VALUES ($1, $2, NULLIF($3, ''), string_to_array($4, ','), $5, $6, $7, 'manual-scan', now())
		`, peer.Address, fallbackPeerName(peer), strings.TrimSpace(peer.Fingerprint), strings.Join(normalizeDomains(peer.Domains), ","), normalizePeerGateway(peer.Gateway), strings.TrimSpace(peer.Version), strings.TrimSpace(peer.MinCompatible)); err != nil {
			return err
		}
	}
	return nil
}

func normalizeDomains(domains []string) []string {
	seen := map[string]bool{}
	var normalized []string
	for _, domain := range domains {
		value := strings.ToLower(strings.TrimSpace(strings.TrimSuffix(domain, ".")))
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		normalized = append(normalized, value)
	}
	sort.Strings(normalized)
	return normalized
}

func fallbackPeerName(peer discoveredPeer) string {
	if strings.TrimSpace(peer.NodeName) != "" {
		return peer.NodeName
	}
	return peer.Address
}

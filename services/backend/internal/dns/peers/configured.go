package peers

import (
	"context"
	"database/sql"
	"strings"
)

func ParseList(raw string) []string {
	var peers []string
	seen := map[string]bool{}
	for _, part := range strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == ';' || r == ' ' || r == '\n' || r == '\t' }) {
		peer := strings.TrimSpace(part)
		if peer == "" || seen[peer] {
			continue
		}
		seen[peer] = true
		peers = append(peers, peer)
	}
	return peers
}

func LoadConfigured(ctx context.Context, db *sql.DB) ([]string, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT address FROM discover_configured_peers ORDER BY address
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var peers []string
	for rows.Next() {
		var address string
		if err := rows.Scan(&address); err != nil {
			return nil, err
		}
		peers = append(peers, address)
	}
	return peers, rows.Err()
}

func ReplaceConfigured(ctx context.Context, db *sql.DB, peers []string) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `DELETE FROM discover_configured_peers`); err != nil {
		return err
	}
	for _, peer := range peers {
		if strings.TrimSpace(peer) == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO discover_configured_peers (address, node_name, fingerprint, source, updated_at)
			SELECT $1, p.node_name, p.fingerprint, 'manual', now()
			FROM (SELECT $1::text AS address) input
			LEFT JOIN discover_peers p ON p.address = input.address
			ON CONFLICT (address) DO UPDATE SET
				node_name = COALESCE(EXCLUDED.node_name, discover_configured_peers.node_name),
				fingerprint = COALESCE(EXCLUDED.fingerprint, discover_configured_peers.fingerprint),
				updated_at = EXCLUDED.updated_at
		`, peer); err != nil {
			return err
		}
	}
	return tx.Commit()
}

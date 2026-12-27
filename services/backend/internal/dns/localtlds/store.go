package localtlds

import (
	"context"
	"database/sql"
	"sort"
	"strings"

	"bindnet/backend/internal/dns/dnsconfig"
)

func loadLocalTLDs(ctx context.Context, db *sql.DB) ([]localTLD, error) {
	cfg, err := dnsconfig.Load(ctx, db)
	if err != nil {
		return nil, err
	}
	entries := map[string]localTLD{}
	for _, raw := range strings.Split(cfg[dnsconfig.KeyLocalTLDs], ",") {
		tld := strings.TrimSpace(strings.ToLower(raw))
		if tld != "" {
			entries[tld] = localTLD{TLD: tld, Mode: "automatic"}
		}
	}
	rows, err := db.QueryContext(ctx, `SELECT tld, address::text FROM local_dns_tlds`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var tld string
		var address sql.NullString
		if err := rows.Scan(&tld, &address); err != nil {
			return nil, err
		}
		entry := localTLD{TLD: tld, Mode: "automatic"}
		if address.Valid {
			entry.Mode, entry.Address = "static", address.String
		}
		entries[tld] = entry
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	result := make([]localTLD, 0, len(entries))
	for _, entry := range entries {
		result = append(result, entry)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].TLD < result[j].TLD })
	return result, nil
}

func replaceLocalTLDs(ctx context.Context, db *sql.DB, entries []localTLD) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := invalidateChangedTLDRecords(ctx, tx, entries); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM local_dns_tlds`); err != nil {
		return err
	}
	for _, entry := range entries {
		var address any
		if entry.Mode == "static" {
			address = entry.Address
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO local_dns_tlds (tld, address) VALUES ($1, $2)`, entry.TLD, address); err != nil {
			return err
		}
	}
	tlds := make([]string, 0, len(entries))
	for _, entry := range entries {
		tlds = append(tlds, entry.TLD)
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO dns_config (key, value, updated_at) VALUES ($1, $2, CURRENT_TIMESTAMP)
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = CURRENT_TIMESTAMP
	`, dnsconfig.KeyLocalTLDs, strings.Join(tlds, ","))
	if err != nil {
		return err
	}
	return tx.Commit()
}

// invalidateChangedTLDRecords remove somente as respostas dinamicas dos
// TLDs que foram alterados ou removidos. Registros manuais e os TLDs que
// nao mudaram permanecem intactos. Entradas legadas sem origin_tld sao
// invalidadas na primeira alteracao por nao ser possivel atribui-las com
// seguranca a um TLD especifico.
func invalidateChangedTLDRecords(ctx context.Context, tx *sql.Tx, entries []localTLD) error {
	rows, err := tx.QueryContext(ctx, `SELECT tld, COALESCE(host(address), '') FROM local_dns_tlds`)
	if err != nil {
		return err
	}
	defer rows.Close()

	previous := map[string]string{}
	for rows.Next() {
		var tld, address string
		if err := rows.Scan(&tld, &address); err != nil {
			return err
		}
		previous[tld] = address
	}
	if err := rows.Err(); err != nil {
		return err
	}

	next := map[string]string{}
	for _, entry := range entries {
		next[entry.TLD] = entry.Address
	}
	changed := make([]string, 0)
	for tld, previousAddress := range previous {
		if nextAddress, exists := next[tld]; !exists || nextAddress != previousAddress {
			changed = append(changed, tld)
		}
	}
	for _, tld := range changed {
		if _, err := tx.ExecContext(ctx, `DELETE FROM local_dns_records WHERE source = 'dynamic' AND origin_tld = $1`, tld); err != nil {
			return err
		}
	}
	if len(changed) > 0 {
		if _, err := tx.ExecContext(ctx, `DELETE FROM local_dns_records WHERE source = 'dynamic' AND origin_tld IS NULL`); err != nil {
			return err
		}
	}
	return nil
}

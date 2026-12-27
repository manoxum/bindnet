package records

import (
	"context"
	"database/sql"
)

// LoadAllRecords le todos os registros existentes - usado para hidratar o
// cache Redis na inicializacao (ver pacote cache).
func LoadAllRecords(ctx context.Context, db *sql.DB) (map[string]int64, error) {
	rows, err := db.QueryContext(ctx, `SELECT hostname, loopback_offset FROM local_dns_records`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records := map[string]int64{}
	for rows.Next() {
		var hostname string
		var offset int64
		if err := rows.Scan(&hostname, &offset); err != nil {
			return nil, err
		}
		records[hostname] = offset
	}
	return records, rows.Err()
}

// GetOrAllocateOffset devolve o offset de loopback ja atribuido a
// "hostname", ou aloca um novo (via local_dns_records_offset_seq) na
// primeira vez que esse hostname e consultado. Concorrencia-segura via
// INSERT ... ON CONFLICT DO NOTHING seguido de SELECT.
func GetOrAllocateOffset(ctx context.Context, db *sql.DB, hostname, originTLD string) (int64, error) {
	var offset int64
	err := db.QueryRowContext(ctx, `SELECT loopback_offset FROM local_dns_records WHERE hostname = $1`, hostname).Scan(&offset)
	if err == nil {
		return offset, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}

	_, err = db.ExecContext(ctx,
		`INSERT INTO local_dns_records (hostname, loopback_offset, source, origin_tld)
		 VALUES ($1, nextval('local_dns_records_offset_seq'), 'dynamic', NULLIF($2, ''))
		 ON CONFLICT (hostname) DO NOTHING`,
		hostname, originTLD,
	)
	if err != nil {
		return 0, err
	}

	err = db.QueryRowContext(ctx, `SELECT loopback_offset FROM local_dns_records WHERE hostname = $1`, hostname).Scan(&offset)
	return offset, err
}

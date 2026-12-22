package dnslog

import (
	"context"
	"database/sql"
)

type Count struct {
	Key   string `json:"key"`
	Count int64  `json:"count"`
}

// Stats resume a ultima hora: totais por tipo e os nomes/clientes mais
// frequentes.
type Stats struct {
	Total      int64   `json:"total"`
	Blocked    int64   `json:"blocked"`
	ByKind     []Count `json:"byKind"`
	TopDomains []Count `json:"topDomains"`
	TopBlocked []Count `json:"topBlocked"`
	TopClients []Count `json:"topClients"`
}

const lastHour = `at > CURRENT_TIMESTAMP - interval '1 hour'`

func loadStats(ctx context.Context, db *sql.DB) (Stats, error) {
	var stats Stats
	var err error
	if stats.ByKind, err = counts(ctx, db, `SELECT kind, count(*) FROM dns_query_log WHERE `+lastHour+` GROUP BY kind ORDER BY 2 DESC`); err != nil {
		return stats, err
	}
	for _, c := range stats.ByKind {
		stats.Total += c.Count
		if c.Key == "blocked" {
			stats.Blocked = c.Count
		}
	}
	if stats.TopDomains, err = counts(ctx, db, `SELECT name, count(*) FROM dns_query_log WHERE `+lastHour+` GROUP BY name ORDER BY 2 DESC LIMIT 10`); err != nil {
		return stats, err
	}
	if stats.TopBlocked, err = counts(ctx, db, `SELECT name, count(*) FROM dns_query_log WHERE `+lastHour+` AND kind = 'blocked' GROUP BY name ORDER BY 2 DESC LIMIT 10`); err != nil {
		return stats, err
	}
	stats.TopClients, err = counts(ctx, db, `SELECT client_ip, count(*) FROM dns_query_log WHERE `+lastHour+` GROUP BY client_ip ORDER BY 2 DESC LIMIT 10`)
	return stats, err
}

func counts(ctx context.Context, db *sql.DB, query string) ([]Count, error) {
	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Count{}
	for rows.Next() {
		var c Count
		if err := rows.Scan(&c.Key, &c.Count); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

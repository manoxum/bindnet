// Package dnslog serve ao painel o registo de consultas DNS gravado pelo
// dns-provider (tabela dns_query_log) e a sua configuracao.
package dnslog

import (
	"context"
	"database/sql"
	"strconv"
	"strings"
	"time"
)

type Entry struct {
	ID         int64     `json:"id"`
	At         time.Time `json:"at"`
	ClientIP   string    `json:"clientIp"`
	View       string    `json:"view"`
	Name       string    `json:"name"`
	QType      string    `json:"qtype"`
	RCode      string    `json:"rcode"`
	Kind       string    `json:"kind"`
	DurationMS int       `json:"durationMs"`
}

type Config struct {
	Enabled        bool `json:"enabled"`
	RetentionHours int  `json:"retentionHours"`
}

// Filter limita a listagem. AfterID > 0 devolve so as mais novas (modo ao
// vivo); senao as Limit mais recentes.
type Filter struct {
	AfterID  int64
	Limit    int
	Search   string
	ClientIP string
	Kind     string
}

func listEntries(ctx context.Context, db *sql.DB, f Filter) ([]Entry, error) {
	where := []string{"id > $1"}
	args := []any{f.AfterID}
	if f.Search != "" {
		args = append(args, "%"+strings.ToLower(f.Search)+"%")
		where = append(where, "name LIKE $"+itoa(len(args)))
	}
	if f.ClientIP != "" {
		args = append(args, f.ClientIP)
		where = append(where, "client_ip = $"+itoa(len(args)))
	}
	if f.Kind != "" {
		args = append(args, f.Kind)
		where = append(where, "kind = $"+itoa(len(args)))
	}
	args = append(args, f.Limit)
	rows, err := db.QueryContext(ctx, `
		SELECT id, at, client_ip, view, name, qtype, rcode, kind, duration_ms
		FROM dns_query_log WHERE `+strings.Join(where, " AND ")+`
		ORDER BY id DESC LIMIT $`+itoa(len(args)), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	entries := []Entry{}
	for rows.Next() {
		var e Entry
		if err := rows.Scan(&e.ID, &e.At, &e.ClientIP, &e.View, &e.Name, &e.QType, &e.RCode, &e.Kind, &e.DurationMS); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, rows.Err()
}

func loadConfig(ctx context.Context, db *sql.DB) (Config, error) {
	cfg := Config{RetentionHours: 24}
	err := db.QueryRowContext(ctx, `SELECT enabled, retention_hours FROM dns_query_log_config WHERE id = 1`).Scan(&cfg.Enabled, &cfg.RetentionHours)
	if err == sql.ErrNoRows {
		return cfg, nil
	}
	return cfg, err
}

func saveConfig(ctx context.Context, db *sql.DB, cfg Config) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO dns_query_log_config (id, enabled, retention_hours, updated_at)
		VALUES (1, $1, $2, CURRENT_TIMESTAMP)
		ON CONFLICT (id) DO UPDATE SET enabled = EXCLUDED.enabled,
			retention_hours = EXCLUDED.retention_hours, updated_at = CURRENT_TIMESTAMP`,
		cfg.Enabled, cfg.RetentionHours)
	return err
}

func clearEntries(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `TRUNCATE dns_query_log`)
	return err
}

func itoa(n int) string { return strconv.Itoa(n) }

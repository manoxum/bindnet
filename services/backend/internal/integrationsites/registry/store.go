// Package registry guarda os sites das integracoes (integration_sites).
package registry

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"bindnet/backend/internal/integrationsites/sitespec"
)

// Site e a linha de integration_sites.
type Site struct {
	Name      string        `json:"name"`
	Ref       string        `json:"ref"`
	TokenID   string        `json:"-"`
	Domains   []string      `json:"domains"`
	SSL       string        `json:"ssl"`
	Spec      sitespec.Spec `json:"spec"`
	CertName  string        `json:"certificate,omitempty"`
	UpdatedAt time.Time     `json:"updatedAt"`
	// Replaced sao os sites desativados por este pedido (nao e gravado).
	Replaced []string `json:"replaced,omitempty"`
}

func Load(ctx context.Context, db *sql.DB, name string) (*Site, error) {
	var s Site
	var raw []byte
	var domains string
	err := db.QueryRowContext(ctx, `SELECT name, ref, token_id, array_to_string(domains, ','), ssl, spec, cert_name, updated_at
		FROM integration_sites WHERE name = $1`, name).Scan(&s.Name, &s.Ref, &s.TokenID, &domains, &s.SSL, &raw, &s.CertName, &s.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	_ = json.Unmarshal(raw, &s.Spec)
	s.Domains = s.Spec.Domains
	return &s, nil
}

func List(ctx context.Context, db *sql.DB, tokenID string) ([]Site, error) {
	query := `SELECT name FROM integration_sites`
	args := []any{}
	if tokenID != "" {
		query += ` WHERE token_id = $1`
		args = append(args, tokenID)
	}
	rows, err := db.QueryContext(ctx, query+` ORDER BY name`, args...)
	if err != nil {
		return nil, err
	}
	var names []string
	for rows.Next() {
		var n string
		if rows.Scan(&n) == nil {
			names = append(names, n)
		}
	}
	rows.Close()
	sites := []Site{}
	for _, n := range names {
		if s, err := Load(ctx, db, n); err == nil && s != nil {
			sites = append(sites, *s)
		}
	}
	return sites, nil
}

func Save(ctx context.Context, db *sql.DB, s Site) error {
	raw, _ := json.Marshal(s.Spec)
	_, err := db.ExecContext(ctx, `
		INSERT INTO integration_sites (name, ref, token_id, domains, ssl, spec, cert_name, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, CURRENT_TIMESTAMP)
		ON CONFLICT (name) DO UPDATE SET ref = $2, token_id = $3, domains = $4, ssl = $5, spec = $6, cert_name = $7,
			updated_at = CURRENT_TIMESTAMP`,
		s.Name, s.Ref, s.TokenID, s.Spec.Domains, s.SSL, raw, s.CertName)
	return err
}

func Delete(ctx context.Context, db *sql.DB, name string) error {
	_, err := db.ExecContext(ctx, `DELETE FROM integration_sites WHERE name = $1`, name)
	return err
}

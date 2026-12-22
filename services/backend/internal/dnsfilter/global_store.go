// Package dnsfilter gere o filtro DNS global (anuncios e rastreadores para
// todos os clientes do dns-provider). O dns-provider le a tabela
// dns_global_filter por poll; o backend so grava e valida.
package dnsfilter

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
)

// GlobalFilter e o formato da API (listas ja separadas).
type GlobalFilter struct {
	Enabled         bool     `json:"enabled"`
	BlockCategories []string `json:"blockCategories"`
	BlockDomains    []string `json:"blockDomains"`
	AllowDomains    []string `json:"allowDomains"`
}

var domainPattern = regexp.MustCompile(`^([a-z0-9_]([a-z0-9_-]{0,61}[a-z0-9_])?\.)*[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

const maxListItems = 5000

func loadGlobal(ctx context.Context, db *sql.DB) (GlobalFilter, error) {
	var filter GlobalFilter
	var categories, block, allow string
	err := db.QueryRowContext(ctx, `
		SELECT enabled, block_categories, block_domains, allow_domains
		FROM dns_global_filter WHERE id = 1`).Scan(&filter.Enabled, &categories, &block, &allow)
	if err == sql.ErrNoRows {
		return GlobalFilter{BlockCategories: []string{"ads", "tracking"}, BlockDomains: []string{}, AllowDomains: []string{}}, nil
	}
	if err != nil {
		return filter, err
	}
	filter.BlockCategories = splitList(categories, ",")
	filter.BlockDomains = splitList(block, "\n")
	filter.AllowDomains = splitList(allow, "\n")
	return filter, nil
}

func saveGlobal(ctx context.Context, db *sql.DB, filter GlobalFilter) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO dns_global_filter (id, enabled, block_categories, block_domains, allow_domains, updated_at)
		VALUES (1, $1, $2, $3, $4, CURRENT_TIMESTAMP)
		ON CONFLICT (id) DO UPDATE SET
			enabled = EXCLUDED.enabled,
			block_categories = EXCLUDED.block_categories,
			block_domains = EXCLUDED.block_domains,
			allow_domains = EXCLUDED.allow_domains,
			updated_at = CURRENT_TIMESTAMP`,
		filter.Enabled, strings.Join(filter.BlockCategories, ","),
		strings.Join(filter.BlockDomains, "\n"), strings.Join(filter.AllowDomains, "\n"))
	return err
}

// normalizeGlobal valida categorias contra hotspot_content_categories e
// normaliza dominios (minusculo, sem ponto final, sem duplicados).
func normalizeGlobal(ctx context.Context, db *sql.DB, filter GlobalFilter) (GlobalFilter, error) {
	known, err := knownCategories(ctx, db)
	if err != nil {
		return filter, err
	}
	for _, slug := range filter.BlockCategories {
		if !known[slug] {
			return filter, fmt.Errorf("categoria desconhecida: %s", slug)
		}
	}
	filter.BlockCategories = dedupe(filter.BlockCategories)
	if filter.BlockDomains, err = normalizeDomains(filter.BlockDomains); err != nil {
		return filter, err
	}
	if filter.AllowDomains, err = normalizeDomains(filter.AllowDomains); err != nil {
		return filter, err
	}
	return filter, nil
}

func normalizeDomains(domains []string) ([]string, error) {
	out := []string{}
	for _, domain := range domains {
		domain = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(domain)), ".")
		if domain == "" {
			continue
		}
		if len(domain) > 253 || !domainPattern.MatchString(domain) {
			return nil, fmt.Errorf("dominio invalido: %s", domain)
		}
		out = append(out, domain)
	}
	out = dedupe(out)
	if len(out) > maxListItems {
		return nil, fmt.Errorf("lista com mais de %d dominios", maxListItems)
	}
	return out, nil
}

func knownCategories(ctx context.Context, db *sql.DB) (map[string]bool, error) {
	rows, err := db.QueryContext(ctx, `SELECT slug FROM hotspot_content_categories`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	known := map[string]bool{}
	for rows.Next() {
		var slug string
		if err := rows.Scan(&slug); err != nil {
			return nil, err
		}
		known[slug] = true
	}
	return known, rows.Err()
}

func splitList(value, sep string) []string {
	out := []string{}
	for _, item := range strings.Split(value, sep) {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}

func dedupe(items []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	return out
}

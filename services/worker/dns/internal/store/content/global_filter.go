package content

import (
	"context"
	"database/sql"
	"strings"
)

// GlobalFilter e o filtro DNS aplicado a todos os clientes (tabela
// dns_global_filter, editada pelo painel).
type GlobalFilter struct {
	Enabled         bool
	BlockCategories []string
	BlockDomains    []string
	AllowDomains    []string
}

// LoadGlobalFilter le a linha unica do filtro global. Tabela ausente ou
// vazia equivale a filtro desligado.
func LoadGlobalFilter(ctx context.Context, db *sql.DB) (GlobalFilter, error) {
	var filter GlobalFilter
	var categories, blockDomains, allowDomains string
	err := db.QueryRowContext(ctx, `
		SELECT enabled, block_categories, block_domains, allow_domains
		FROM dns_global_filter WHERE id = 1`).Scan(&filter.Enabled, &categories, &blockDomains, &allowDomains)
	if err == sql.ErrNoRows {
		return GlobalFilter{}, nil
	}
	if err != nil {
		return GlobalFilter{}, err
	}
	filter.BlockCategories = SplitList(categories)
	filter.BlockDomains = SplitList(blockDomains)
	filter.AllowDomains = SplitList(allowDomains)
	return filter, nil
}

// SplitList aceita itens separados por virgula, espaco ou quebra de linha,
// normalizados para minusculo e sem ponto final.
func SplitList(value string) []string {
	items := []string{}
	for _, item := range strings.FieldsFunc(value, func(r rune) bool {
		return r == ',' || r == '\n' || r == '\r' || r == ' ' || r == '\t'
	}) {
		item = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(item)), ".")
		if item != "" {
			items = append(items, item)
		}
	}
	return items
}

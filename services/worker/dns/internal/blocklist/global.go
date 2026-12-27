package blocklist

import (
	"context"
	"database/sql"

	"bindnet/dns-provider/internal/store/content"
)

// buildGlobal monta o filtro DNS global (dns_global_filter) como um plano
// sem bloqueio por omissao. Desligado devolve nil, e nenhuma categoria
// extra e carregada para a memoria.
func buildGlobal(ctx context.Context, db *sql.DB) (*plan, []string, error) {
	filter, err := content.LoadGlobalFilter(ctx, db)
	if err != nil || !filter.Enabled {
		return nil, nil, err
	}
	global := &plan{
		blockDomains:    toSet(filter.BlockDomains),
		allowDomains:    toSet(filter.AllowDomains),
		blockCategories: filter.BlockCategories,
	}
	return global, filter.BlockCategories, nil
}

func toSet(items []string) map[string]struct{} {
	set := make(map[string]struct{}, len(items))
	for _, item := range items {
		set[item] = struct{}{}
	}
	return set
}

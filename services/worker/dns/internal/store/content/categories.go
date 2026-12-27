package content

import (
	"context"
	"database/sql"
	"strconv"
	"strings"
)

// LoadCategoryDomains devolve, por slug, o conjunto de dominios
// materializados - SO das categorias em "slugs" (as referenciadas por
// algum plano). Carregar so o necessario evita puxar listas gigantes
// (ex.: malware com milhoes de dominios) que nenhum plano usa para a
// memoria do dns-provider. Chamada quando a assinatura de conteudo muda
// (ver blocklist.Store).
func LoadCategoryDomains(ctx context.Context, db *sql.DB, slugs []string) (map[string]map[string]struct{}, error) {
	out := map[string]map[string]struct{}{}
	if len(slugs) == 0 {
		return out, nil
	}
	placeholders := make([]string, len(slugs))
	args := make([]any, len(slugs))
	for i, slug := range slugs {
		placeholders[i] = "$" + strconv.Itoa(i+1)
		args[i] = slug
	}
	rows, err := db.QueryContext(ctx,
		`SELECT category_slug, domain FROM hotspot_content_category_domains WHERE category_slug IN (`+strings.Join(placeholders, ",")+`)`,
		args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var slug, domain string
		if err := rows.Scan(&slug, &domain); err != nil {
			return nil, err
		}
		set := out[slug]
		if set == nil {
			set = map[string]struct{}{}
			out[slug] = set
		}
		set[domain] = struct{}{}
	}
	return out, rows.Err()
}

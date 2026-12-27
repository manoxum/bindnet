// content/blocklists/sync.go baixa as blocklists publicas das categorias
// (formato hosts) e materializa os dominios em
// hotspot_content_category_domains. Roda como loop de fundo (cadencia
// longa) e sob gatilho manual (POST .../categories/{slug}/sync). O
// backend tem egress de internet e Postgres; nao adiciona dependencia
// nova (net/http + bufio da stdlib).
package blocklists

import (
	"database/sql"
	"log"
	"time"

	"bindnet/backend/internal/hotspot/store/contentstore"
)

// contentSyncMinInterval evita re-baixar listas gigantes a cada restart:
// uma categoria so e re-sincronizada pelo loop se nunca foi ou se o
// ultimo sync passou desse intervalo.
const contentSyncMinInterval = 20 * time.Hour

// StartSyncLoop sincroniza as categorias com fonte
// publica de tempos em tempos - primeira passada logo apos o boot (com
// pequeno atraso para nao competir com a subida do resto), depois na
// cadencia informada.
func StartSyncLoop(db *sql.DB, interval time.Duration) {
	time.Sleep(30 * time.Second)
	syncStaleContentCategories(db)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for range ticker.C {
		syncStaleContentCategories(db)
	}
}

func syncStaleContentCategories(db *sql.DB) {
	cats, err := contentstore.ContentCategoriesToSync(db)
	if err != nil {
		log.Printf("[backend] sync de conteudo: falha ao listar categorias: %v", err)
		return
	}
	for _, cat := range cats {
		if cat.LastSyncedAt != nil && time.Since(*cat.LastSyncedAt) < contentSyncMinInterval {
			continue
		}
		if err := syncContentCategory(db, cat); err != nil {
			log.Printf("[backend] sync da categoria %s falhou: %v", cat.Slug, err)
		}
	}
}

// syncContentCategory baixa todas as URLs de origem da categoria, junta
// e deduplica os dominios e substitui a materializacao no Postgres.
func syncContentCategory(db *sql.DB, cat contentstore.ContentCategory) error {
	seen := map[string]struct{}{}
	var domains []string
	for _, url := range splitSourceURLs(cat.SourceURLs) {
		fetched, err := fetchHostsDomains(url)
		if err != nil {
			return err
		}
		for _, d := range fetched {
			if _, ok := seen[d]; ok {
				continue
			}
			seen[d] = struct{}{}
			domains = append(domains, d)
		}
	}
	if err := contentstore.ReplaceCategoryDomains(db, cat.Slug, domains); err != nil {
		return err
	}
	log.Printf("[backend] categoria de conteudo %s sincronizada: %d dominio(s)", cat.Slug, len(domains))
	return nil
}

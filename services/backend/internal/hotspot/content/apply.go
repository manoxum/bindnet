package content

import (
	"context"
	"database/sql"
	"log"

	"bindnet/backend/internal/hotspot/content/effective"
	"bindnet/backend/internal/hotspot/firewall"
	"bindnet/backend/internal/workerapi"
)

// applyContentLive reaplica o conteudo agora (best-effort): republica o
// mapa IP->plano e reaplica as zonas do firewall (que passam a incluir as
// regras de IP do plano). Chamado em toda mutacao de plano/regra/vinculo.
func applyContentLive(ctx context.Context, db *sql.DB, worker *workerapi.Client) {
	if err := effective.PublishBindings(ctx, db, worker); err != nil {
		log.Printf("[backend] publicacao do mapa IP->plano de conteudo falhou: %v", err)
	}
	firewall.ApplyLive(ctx, db, worker)
	effective.ApplyDNSForceLive(ctx, db, worker)
}

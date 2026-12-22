// Package localservices provisiona os quatro endereços HTTPS no arranque.
package localservices

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"

	"bindnet/backend/internal/dns"
	"bindnet/backend/internal/workerapi"
)

// Start espera a inicialização do nginx de borda sem bloquear a API do painel.
// O emissor reaproveita a CA carregada pelo backend e material persistido.
func Start(ctx context.Context, db *sql.DB, worker *workerapi.Client, ensure func(string, []string) error) {
	for {
		if err := provision(ctx, "/nginx-config", db, worker, ensure); err == nil {
			log.Println("[backend] domínios HTTPS locais preparados")
			return
		} else {
			log.Printf("[backend] aguardando provisionamento HTTPS local: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(10 * time.Second):
		}
	}
}

func provision(ctx context.Context, root string, db *sql.DB, worker *workerapi.Client, ensure func(string, []string) error) error {
	for _, s := range sites {
		upgraded, err := upgradeLegacy(root, s)
		if err != nil {
			return err
		}
		if upgraded {
			log.Printf("[backend] site %s antigo (nginx-ui) atualizado", s.name)
		}
		occupied, err := conflicts(root, s)
		if err != nil {
			return err
		}
		if occupied {
			log.Printf("[backend] site existente para %s preservado", s.name)
			continue
		}
		if err := ensure(s.name, s.domains); err != nil {
			return err
		}
		if err := install(root, s); err != nil {
			return err
		}
	}
	config, err := dns.HostDNSConfig(ctx, db)
	if err != nil {
		return err
	}
	return worker.Call(ctx, http.MethodPost, "/edge/activate", config, nil)
}

package discover

import (
	"context"
	"database/sql"
	"sync"
	"time"

	"bindnet/dns-provider/internal/store"
)

// KeyVisible (dns_config) liga a localizacao: com "false" a busca na rede de
// outros Bindnets nao encontra este no (o emparelhamento continua a funcionar
// pelo endereco indicado a mao). Sem a chave vale "true".
const KeyVisible = "DISCOVER_VISIBLE"

// scanQuery marca o pedido de /discover/info feito pela busca na rede;
// quem consulta um vizinho ja emparelhado nao a envia e continua a responder.
const scanQuery = "scan"

// visibility le a chave do Postgres com uma pequena cache: o painel altera-a
// sem reiniciar o dns-provider.
type visibility struct {
	db     *sql.DB
	mu     sync.Mutex
	value  bool
	readAt time.Time
	loaded bool
}

func newVisibility(db *sql.DB) *visibility { return &visibility{db: db} }

func (v *visibility) visible() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.loaded && time.Since(v.readAt) < 3*time.Second {
		return v.value
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	config, err := store.LoadDNSConfig(ctx, v.db)
	if err != nil {
		if v.loaded {
			return v.value
		}
		return true
	}
	v.value, v.readAt, v.loaded = config[KeyVisible] != "false", time.Now(), true
	return v.value
}

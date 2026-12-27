// Package settings le do dns_config as chaves da descoberta que mudam sem reinicio.
package settings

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

// ScanQuery marca o pedido de /discover/info feito pela busca na rede;
// quem consulta um vizinho ja emparelhado nao a envia e continua a responder.
const ScanQuery = "scan"

// Settings le o dns_config do Postgres com uma pequena cache: o painel
// altera as chaves sem reiniciar o dns-provider.
type Settings struct {
	db     *sql.DB
	mu     sync.Mutex
	values map[string]string
	readAt time.Time
	loaded bool
}

func New(db *sql.DB) *Settings { return &Settings{db: db} }

// get devolve o valor de uma chave ("" se nao existe); se a leitura falhar
// mantem os valores anteriores, e sem nenhum devolve ok=false.
func (s *Settings) get(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.loaded && time.Since(s.readAt) < 3*time.Second {
		return s.values[key], true
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	config, err := store.LoadDNSConfig(ctx, s.db)
	if err != nil {
		if s.loaded {
			return s.values[key], true
		}
		return "", false
	}
	s.values, s.readAt, s.loaded = config, time.Now(), true
	return s.values[key], true
}

func (s *Settings) Visible() bool {
	value, ok := s.get(KeyVisible)
	return !ok || value != "false"
}

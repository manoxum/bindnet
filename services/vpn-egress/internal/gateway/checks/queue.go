// Package checks testa servidores e perfis ligando um tunel verdadeiro a cada um.
package checks

import (
	"bindnet/vpn-egress/internal/catalog"
	"bindnet/vpn-egress/internal/gateway/slots"
	"bindnet/vpn-egress/internal/profiles"
	"context"
	"sync"
	"time"
)

const (
	testTimeout  = 60 * time.Second // prazo de cada teste (ligacao OpenVPN e sonda HTTPS)
	testParallel = 2                // testes em simultaneo; cada um ocupa um slot tunN
	testBatch    = 30               // servidores testados por descoberta
	testFresh    = 30 * time.Minute // um teste mais recente que isto nao se repete sozinho
	testWait     = 3 * time.Second  // espera por um slot livre
)

// Queue e a fila de testes de servidores. Um teste liga um tunel verdadeiro
// pelo mesmo alocador dos clientes (Hold), por isso nunca partilha um slot com
// um worker em uso: sem slot livre espera, e no fim para o worker que criou.
type Queue struct {
	ctx      context.Context
	pool     *slots.Pool
	profiles *profiles.Store
	catalog  *catalog.Store

	mu      sync.Mutex
	pending []string
	queued  map[string]bool
	running map[string]bool
	workers int
	batch   int
	done    int
	total   int
}

func New(ctx context.Context, pool *slots.Pool, profiles *profiles.Store, catalog *catalog.Store) *Queue {
	return &Queue{ctx: ctx, pool: pool, profiles: profiles, catalog: catalog}
}

// Add agenda testes de servidores e devolve quantos entraram na fila.
func (q *Queue) Add(ids []string) int {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.queued == nil {
		q.queued, q.running = map[string]bool{}, map[string]bool{}
	}
	if len(q.pending) == 0 && len(q.running) == 0 { // lote novo
		q.done, q.total = 0, 0
		q.batch++
	}
	added := 0
	for _, id := range ids {
		if id == "" || q.queued[id] || q.running[id] {
			continue
		}
		q.queued[id] = true
		q.pending = append(q.pending, id)
		added++
	}
	q.total += added
	for q.workers < testParallel && q.workers < len(q.pending) {
		q.workers++
		go q.testLoop()
	}
	return added
}

func (q *Queue) testLoop() {
	for {
		q.mu.Lock()
		if len(q.pending) == 0 || q.ctx.Err() != nil {
			q.workers--
			q.mu.Unlock()
			return
		}
		id := q.pending[0]
		q.pending = q.pending[1:]
		delete(q.queued, id)
		q.running[id] = true
		q.mu.Unlock()
		q.testServer(id)
		q.mu.Lock()
		delete(q.running, id)
		q.done++
		q.mu.Unlock()
	}
}

// Progress devolve o estado do lote atual.
func (q *Queue) Progress() catalog.TestProgress {
	q.mu.Lock()
	defer q.mu.Unlock()
	return catalog.TestProgress{Running: len(q.pending) > 0 || len(q.running) > 0, Batch: q.batch, Done: q.done, Total: q.total}
}

func (q *Queue) State(id string) (testing, queued bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.running[id], q.queued[id]
}

// AddDiscovered testa os melhores servidores ainda por testar, depois
// de uma descoberta pedida pelo operador. Sem descoberta nada contacta relays.
func (q *Queue) AddDiscovered() {
	q.Add(q.catalog.Pending(testBatch, testFresh, time.Now()))
}

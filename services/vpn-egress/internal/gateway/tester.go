package gateway

import (
	"bindnet/vpn-egress/internal/catalog"
	"bindnet/vpn-egress/internal/profiles"
	"bindnet/vpn-egress/internal/selection"
	"context"
	"errors"
	"log"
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

// testQueue e a fila de testes de servidores. Um teste liga um tunel verdadeiro
// pelo mesmo alocador dos clientes (Hold), por isso nunca partilha um slot com
// um worker em uso: sem slot livre espera, e no fim para o worker que criou.
type testQueue struct {
	mu      sync.Mutex
	pending []string
	queued  map[string]bool
	running map[string]bool
	workers int
	batch   int
	done    int
	total   int
}

// QueueTests agenda testes de servidores e devolve quantos entraram na fila.
func (p *Pool) QueueTests(ids []string) int {
	q := &p.tests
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
		go p.testLoop()
	}
	return added
}

func (p *Pool) testLoop() {
	q := &p.tests
	for {
		q.mu.Lock()
		if len(q.pending) == 0 || p.ctx.Err() != nil {
			q.workers--
			q.mu.Unlock()
			return
		}
		id := q.pending[0]
		q.pending = q.pending[1:]
		delete(q.queued, id)
		q.running[id] = true
		q.mu.Unlock()
		p.testServer(id)
		q.mu.Lock()
		delete(q.running, id)
		q.done++
		q.mu.Unlock()
	}
}

// TestProgress devolve o estado do lote atual.
func (p *Pool) TestProgress() catalog.TestProgress {
	q := &p.tests
	q.mu.Lock()
	defer q.mu.Unlock()
	return catalog.TestProgress{Running: len(q.pending) > 0 || len(q.running) > 0, Batch: q.batch, Done: q.done, Total: q.total}
}

func (p *Pool) testState(id string) (testing, queued bool) {
	q := &p.tests
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.running[id], q.queued[id]
}

// testServer testa um servidor: liga-o por um worker de politica «server»,
// espera o veredicto, grava-o pelo ID do servidor e para o worker.
func (p *Pool) testServer(id string) {
	ctx, cancel := context.WithTimeout(p.ctx, testTimeout)
	defer cancel()
	policy := selection.Policy{Mode: "server", ServerID: id}
	isProfile := profiles.IsProfileID(id)
	if isProfile { // perfil .ovpn importado: o worker tem um unico candidato, o proprio perfil
		policy = selection.Policy{Mode: "profile", ProfileID: id}
	}
	var hold *Hold
	for {
		var err error
		if p.spareSlot() {
			if hold, err = p.Hold(ctx, policy); err == nil {
				break
			}
		} else {
			err = ErrCapacity
		}
		if !errors.Is(err, ErrCapacity) || ctx.Err() != nil {
			log.Printf("[vpn-egress] teste de %s adiado: %v", id, err)
			return
		}
		select {
		case <-ctx.Done():
			log.Printf("[vpn-egress] teste de %s adiado: sem slot livre", id)
			return
		case <-time.After(testWait):
		}
	}
	defer p.endTest(hold)
	started := time.Now()
	if worker, ok := hold.entry.worker.(interface{ RetryCandidate(string) bool }); ok {
		worker.RetryCandidate(id) // o teste ignora a espera de falhas anteriores
	}
	healthy, reason := verdict(ctx, hold, id, started)
	var err error
	if isProfile {
		_, err = p.profiles.RecordTest(id, healthy, reason, time.Now())
	} else {
		_, err = p.catalog.RecordTest(id, healthy, reason, time.Now())
	}
	if err != nil {
		log.Printf("[vpn-egress] não foi possível gravar o teste de %s: %v", id, err)
	}
}

// spareSlot diz se um teste pode ocupar um slot sem tirar o tunel a um cliente
// do hotspot: precisa de um slot livre e, havendo clientes ligados, de outro
// slot livre alem desse (um pedido de cliente nunca fica sem slot por causa de testes).
func (p *Pool) spareSlot() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	free, busy := 0, false
	for _, e := range p.slots {
		if e == nil {
			free++
		} else if e.active > 0 && !e.closing {
			busy = true
		}
	}
	return free >= 2 || (free == 1 && !busy) || (free == 0 && !busy && len(p.slots) > 0)
}

// verdict espera que o worker verifique o servidor (saida por IP publico
// diferente do direto) ou o recuse depois de started.
func verdict(ctx context.Context, hold *Hold, id string, started time.Time) (bool, string) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		status := hold.Status()
		if ready, _ := status["ready"].(bool); ready && status["currentServerId"] == id {
			return true, ""
		}
		rows, _ := status["servers"].([]map[string]any)
		for _, row := range rows {
			if row["id"] != id {
				continue
			}
			if checked, _ := row["checkedAt"].(time.Time); checked.After(started) {
				if healthy, _ := row["healthy"].(bool); healthy {
					return true, ""
				}
				reason, _ := row["error"].(string)
				if reason == "" {
					reason = "o servidor não respondeu ao teste"
				}
				return false, reason
			}
		}
		select {
		case <-ctx.Done():
			return false, "o teste excedeu o prazo"
		case <-ticker.C:
		}
	}
}

// endTest para o worker criado so para o teste (a menos que um cliente o use
// tambem) e liberta a reserva.
func (p *Pool) endTest(hold *Hold) {
	e := hold.entry
	p.mu.Lock()
	if e.active == 1 && !e.closing && p.entries[e.policy.Key()] == e {
		e.closing = true
		delete(p.entries, e.policy.Key())
		e.cancel()
		p.signalLocked()
	}
	p.mu.Unlock()
	hold.Release()
}

// scheduleDiscoveredTests testa os melhores servidores ainda por testar, depois
// de uma descoberta pedida pelo operador. Sem descoberta nada contacta relays.
func (p *Pool) scheduleDiscoveredTests() {
	p.QueueTests(p.catalog.Pending(testBatch, testFresh, time.Now()))
}

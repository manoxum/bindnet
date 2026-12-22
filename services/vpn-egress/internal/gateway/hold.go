package gateway

import (
	"bindnet/vpn-egress/internal/selection"
	"context"
	"sync"
)

// Hold reserva um worker sem pedidos HTTP: serve o encaminhamento de clientes
// do hotspot, que usam o tunel pelo kernel e nao por este processo. Enquanto
// existir, o worker nao pode ser retirado para dar lugar a outra politica.
type Hold struct {
	pool  *Pool
	entry *entry
	once  sync.Once
}

func (p *Pool) Hold(ctx context.Context, policy selection.Policy) (*Hold, error) {
	e, err := p.acquire(ctx, policy)
	if err != nil {
		return nil, err
	}
	return &Hold{pool: p, entry: e}, nil
}

// Slot e o indice do dispositivo tunN deste worker.
func (h *Hold) Slot() int { return h.entry.slot }

// Alive diz se o worker reservado continua a ser o da politica (nao foi parado
// pelo operador nem substituido).
func (h *Hold) Alive() bool {
	h.pool.mu.Lock()
	defer h.pool.mu.Unlock()
	return !h.entry.closing && h.pool.entries[h.entry.policy.Key()] == h.entry && h.pool.slots[h.entry.slot] == h.entry
}

func (h *Hold) Status() map[string]any { return h.entry.worker.Status() }

func (h *Hold) Release() { h.once.Do(func() { h.pool.release(h.entry) }) }

package slots

import (
	"bindnet/vpn-egress/internal/selection"
	"context"
)

func (p *Pool) signalLocked() { close(p.changed); p.changed = make(chan struct{}) }

func (p *Pool) acquire(ctx context.Context, policy selection.Policy) (*entry, error) {
	policy, err := policy.Normalize()
	if err != nil {
		return nil, err
	}
	for {
		if err = ctx.Err(); err != nil {
			return nil, err
		}
		p.mu.Lock()
		if err = p.ctx.Err(); err != nil {
			p.mu.Unlock()
			return nil, err
		}
		e := p.entries[policy.Key()]
		if e == nil {
			for slot, occupant := range p.slots {
				if occupant == nil {
					e = p.startLocked(slot, policy)
					break
				}
			}
		}
		if e != nil {
			p.clock++
			e.active++
			e.used = p.clock
			p.mu.Unlock()
			return e, nil
		}
		var idle *entry
		closing := false
		for _, occupant := range p.slots {
			if occupant.closing {
				closing = true
				continue
			}
			if occupant.active == 0 && (idle == nil || occupant.used < idle.used) {
				idle = occupant
			}
		}
		if idle == nil && !closing {
			p.mu.Unlock()
			return nil, ErrCapacity
		}
		if idle != nil {
			idle.closing = true
			delete(p.entries, idle.policy.Key())
			idle.cancel()
		}
		changed := p.changed
		p.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-p.ctx.Done():
			return nil, p.ctx.Err()
		case <-changed:
		}
	}
}

func (p *Pool) release(e *entry) {
	p.mu.Lock()
	e.active--
	p.clock++
	e.used = p.clock
	p.signalLocked()
	p.mu.Unlock()
}

// Spare diz se um teste pode ocupar um slot sem tirar o tunel a um cliente
// do hotspot: precisa de um slot livre e, havendo clientes ligados, de outro
// slot livre alem desse (um pedido de cliente nunca fica sem slot por causa de testes).
func (p *Pool) Spare() bool {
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

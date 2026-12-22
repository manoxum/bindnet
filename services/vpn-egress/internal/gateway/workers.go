package gateway

import (
	"bindnet/vpn-egress/internal/selection"
	"context"
	"fmt"
	"path/filepath"
)

func (p *Pool) signalLocked() { close(p.changed); p.changed = make(chan struct{}) }

func (p *Pool) startLocked(slot int, policy selection.Policy) *entry {
	ctx, cancel := context.WithCancel(p.ctx)
	path := filepath.Join(p.root, "workers", fmt.Sprintf("slot-%d", slot), "pool.json")
	p.sequence++
	e := &entry{worker: p.makeWorker(path, p.root, fmt.Sprintf("tun%d", slot), 0x5745+uint32(slot), policy),
		id: fmt.Sprintf("worker-%s-%d", p.nonce, p.sequence), policy: policy, slot: slot, cancel: cancel, done: make(chan struct{})}
	p.slots[slot], p.entries[policy.Key()] = e, e
	go func() {
		e.worker.Run(ctx)
		p.mu.Lock()
		if p.entries[policy.Key()] == e {
			delete(p.entries, policy.Key())
		}
		if p.slots[slot] == e {
			p.slots[slot] = nil
		}
		close(e.done)
		p.signalLocked()
		p.mu.Unlock()
	}()
	return e
}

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

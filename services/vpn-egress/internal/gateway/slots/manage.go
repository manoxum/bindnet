package slots

import "bindnet/vpn-egress/internal/selection"

func (p *Pool) RotateGeneration(policy selection.Policy, generation uint64, reason string) bool {
	policy, err := policy.Normalize()
	if err != nil || generation == 0 {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	e := p.entries[policy.Key()]
	return p.ctx.Err() == nil && e != nil && !e.closing && e.worker.RotateGeneration(generation, reason)
}

// ManageWorker uses the incarnation ID and observed generation together, so an
// action from an old screen cannot stop a replacement using the same TUN slot.
func (p *Pool) ManageWorker(id, action string, generation uint64) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, e := range p.slots {
		if e == nil || e.id != id || e.closing {
			continue
		}
		current, _ := e.worker.Status()["generation"].(uint64)
		if current != generation {
			return false
		}
		switch action {
		case "rotate":
			return generation != 0 && e.worker.RotateGeneration(generation, "operator requested rotation")
		case "stop":
			e.closing = true
			delete(p.entries, e.policy.Key())
			e.cancel()
			p.signalLocked()
			return true
		}
	}
	return false
}

// RetryCandidate retira a espera de um servidor em todos os workers ativos.
func (p *Pool) RetryCandidate(id string) bool {
	found := false
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, e := range p.slots {
		if e == nil || e.closing {
			continue
		}
		if worker, ok := e.worker.(interface{ RetryCandidate(string) bool }); ok {
			found = worker.RetryCandidate(id) || found
		}
	}
	return found
}

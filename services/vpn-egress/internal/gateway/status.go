package gateway

import "bindnet/vpn-egress/internal/selection"

func (p *Pool) snapshot() map[string]any {
	p.mu.Lock()
	defer p.mu.Unlock()
	status := map[string]any{"ready": false, "candidates": 0, "tested": 0, "healthy": 0,
		"exitIP": "", "generation": uint64(0), "servers": []map[string]any{}}
	rows := []map[string]any{}
	for _, e := range p.slots {
		if e == nil {
			continue
		}
		row := e.worker.Status()
		if e.policy.Key() == (selection.Policy{Mode: "automatic"}).Key() && !e.closing {
			for key, value := range row {
				status[key] = value
			}
		}
		row["id"], row["policy"], row["slot"], row["active"], row["retiring"] = e.id, e.policy, e.slot, e.active, e.closing
		rows = append(rows, row)
	}
	status["workers"], status["maxWorkers"], status["activeWorkers"] = rows, p.limit, len(rows)
	return status
}

// Candidate inventories are returned once by Overview, never once per worker.
func summarize(status map[string]any) map[string]any {
	workers, _ := status["workers"].([]map[string]any)
	for _, worker := range workers {
		delete(worker, "servers")
	}
	return status
}

func (p *Pool) Status() map[string]any { return summarize(p.snapshot()) }

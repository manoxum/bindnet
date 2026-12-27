package node

import (
	"sync"
	"time"
)

// locateCooldown evita varrer a rede a cada ciclo.
const locateCooldown = 5 * time.Minute

type Reach struct {
	mu       sync.Mutex
	failing  map[string]bool
	lastScan time.Time
}

// Set regista se o canal falha e devolve o estado anterior.
func (r *Reach) Set(id string, failing bool) (was bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failing == nil {
		r.failing = map[string]bool{}
	}
	was = r.failing[id]
	if failing {
		r.failing[id] = true
	} else {
		delete(r.failing, id)
	}
	return was
}

func (r *Reach) IsFailing(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.failing[id]
}

// Due diz se ja pode varrer a rede de novo, e marca a varredura.
func (r *Reach) Due(now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if now.Sub(r.lastScan) < locateCooldown {
		return false
	}
	r.lastScan = now
	return true
}

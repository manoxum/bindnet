// Package slots atribui a cada politica VPN um worker isolado num slot tunN.
package slots

import (
	"bindnet/vpn-egress/internal/selection"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"sync"
)

const MaxWorkers = 8

var ErrCapacity = errors.New("all VPN tunnel slots are in use")

type Worker interface {
	Run(context.Context)
	ClientFor(selection.Policy) *http.Client
	DialFor(context.Context, selection.Policy, string) (net.Conn, error)
	Status() map[string]any
	RotateGeneration(uint64, string) bool
}

type Factory func(string, string, string, uint32, selection.Policy) Worker

type entry struct {
	id           string
	worker       Worker
	policy       selection.Policy
	slot, active int
	used         uint64
	closing      bool
	cancel       context.CancelFunc
	done         chan struct{}
}

// Pool reparte um numero fixo de dispositivos tunN pelas politicas em uso.
type Pool struct {
	mu         sync.Mutex
	ctx        context.Context
	root       string
	limit      int
	clock      uint64
	sequence   uint64
	nonce      string
	entries    map[string]*entry
	slots      []*entry
	makeWorker Factory
	changed    chan struct{}
}

func New(ctx context.Context, root string, limit int, create Factory) *Pool {
	if limit < 1 || limit > MaxWorkers {
		limit = MaxWorkers
	}
	p := &Pool{ctx: ctx, root: root, limit: limit, entries: map[string]*entry{}, slots: make([]*entry, limit),
		makeWorker: create, changed: make(chan struct{})}
	var nonce [8]byte
	_, _ = rand.Read(nonce[:])
	p.nonce = hex.EncodeToString(nonce[:])
	return p
}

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

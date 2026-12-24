// Package gateway assigns each VPN policy an independent, bounded tunnel worker.
package gateway

import (
	"bindnet/vpn-egress/internal/catalog"
	"bindnet/vpn-egress/internal/profiles"
	"bindnet/vpn-egress/internal/selection"
	"bindnet/vpn-egress/internal/tunnel"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"path/filepath"
	"sync"
)

const MaxWorkers = 8

var ErrCapacity = errors.New("all VPN tunnel slots are in use")

type worker interface {
	Run(context.Context)
	ClientFor(selection.Policy) *http.Client
	DialFor(context.Context, selection.Policy, string) (net.Conn, error)
	Status() map[string]any
	RotateGeneration(uint64, string) bool
}

type factory func(string, string, string, uint32, selection.Policy) worker

type entry struct {
	id           string
	worker       worker
	policy       selection.Policy
	slot, active int
	used         uint64
	closing      bool
	cancel       context.CancelFunc
	done         chan struct{}
}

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
	makeWorker factory
	profiles   *profiles.Store
	changed    chan struct{}
	catalog    *catalog.Store
	tests      testQueue
}

// New nao liga nenhum tunel: cada politica recebe o seu worker so quando algo o pede
// (assim uma instalacao sem VPN nunca contacta relays publicos). A full pool only retires idle workers, after their processes terminate.
func New(ctx context.Context, dataRoot string, maxWorkers int) *Pool {
	p := newPool(ctx, dataRoot, maxWorkers, func(path, root, device string, mark uint32, policy selection.Policy) worker {
		return tunnel.NewWorker(path, root, device, mark, policy)
	})
	go p.reapExpiredProfiles()
	return p
}

func newPool(ctx context.Context, root string, limit int, create factory) *Pool {
	if limit < 1 || limit > MaxWorkers {
		limit = MaxWorkers
	}
	p := &Pool{ctx: ctx, root: root, limit: limit, entries: map[string]*entry{}, slots: make([]*entry, limit),
		makeWorker: create, profiles: profiles.New(filepath.Join(root, "uploads")), changed: make(chan struct{})}
	p.catalog = catalog.New(root)
	p.catalog.OnDiscovered(p.scheduleDiscoveredTests)
	var nonce [8]byte
	_, _ = rand.Read(nonce[:])
	p.nonce = hex.EncodeToString(nonce[:])
	return p
}

func (p *Pool) ProfileStore() *profiles.Store { return p.profiles }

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

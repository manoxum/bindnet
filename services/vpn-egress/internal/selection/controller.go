package selection

import (
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"fmt"
	"sync"
	"time"
)

type Controller struct {
	mu      sync.Mutex
	desired Policy
	current *vpngate.Server
	active  int
	pending bool
	changed chan struct{}
	rotate  func(string)
	waiters map[string]int
	fixed   bool
}

func New(rotate func(string)) *Controller {
	return &Controller{desired: Policy{Mode: "automatic"}, changed: make(chan struct{}), rotate: rotate, waiters: map[string]int{}}
}

// NewFor fixes a worker's candidate set for its entire lifetime.
func NewFor(policy Policy, rotate func(string)) *Controller {
	c := New(rotate)
	c.desired, c.fixed = policy, true
	return c
}
func (c *Controller) notify() { close(c.changed); c.changed = make(chan struct{}) }
func (c *Controller) Verified(server vpngate.Server) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.current = &server
	c.notify()
}
func (c *Controller) Invalidate() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.current = nil
	c.notify()
}
func (c *Controller) Acquire(ctx context.Context, p Policy) (func(), error) {
	var err error
	if p, err = p.Normalize(); err != nil {
		return nil, err
	}
	c.mu.Lock()
	if c.fixed && c.desired.Key() != p.Key() {
		c.mu.Unlock()
		return nil, fmt.Errorf("VPN policy differs from this worker")
	}
	c.waiters[p.Key()]++
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		c.waiters[p.Key()]--
		if c.waiters[p.Key()] == 0 && c.pending && c.desired.Key() == p.Key() {
			c.pending = false
			c.notify()
		}
		c.mu.Unlock()
	}()
	for {
		c.mu.Lock()
		if c.current != nil && p.Matches(*c.current) && (!c.pending || c.desired.Key() == p.Key()) {
			c.active++
			c.pending = false
			c.notify()
			c.mu.Unlock()
			var once sync.Once
			return func() { once.Do(func() { c.mu.Lock(); c.active--; c.notify(); c.mu.Unlock() }) }, nil
		}
		change := false
		if c.active == 0 && !c.pending && c.desired.Key() != p.Key() {
			c.desired = p
			c.pending = true
			c.current = nil
			c.notify()
			change = true
		}
		changed := c.changed
		c.mu.Unlock()
		if change {
			c.rotate("VPN selection changed")
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-changed:
		}
	}
}

// Reuse the existing measured-health/cooldown ordering inside the allowed set.
func (c *Controller) Next(pool vpngate.Pool, now time.Time) int {
	return c.NextAllowed(pool, now, func(vpngate.Server) bool { return true })
}

func (c *Controller) NextAllowed(pool vpngate.Pool, now time.Time, allowed func(vpngate.Server) bool) int {
	c.mu.Lock()
	p := c.desired
	c.mu.Unlock()
	if p.Mode != "ordered" {
		return nextTier(pool, now, func(s vpngate.Server) bool { return allowed(s) && p.Matches(s) })
	}
	// Por prioridade: a 1.a fonte com algum candidato disponivel (fora de
	// quarentena) ganha; so se nenhum servir se desce para a seguinte.
	for tier := range p.Sources {
		if index := nextTier(pool, now, func(s vpngate.Server) bool { return allowed(s) && p.Tier(s) == tier }); index >= 0 {
			return index
		}
	}
	return -1
}

func nextTier(pool vpngate.Pool, now time.Time, match func(vpngate.Server) bool) int {
	subset := vpngate.Pool{UpdatedAt: pool.UpdatedAt}
	indices := []int{}
	for i, r := range pool.Records {
		if match(r.Server) && (now.Sub(pool.UpdatedAt) <= 24*time.Hour || r.Server.Local) {
			subset.Records = append(subset.Records, r)
			indices = append(indices, i)
		}
	}
	// Explicit imported profiles do not expire with an unrelated public feed.
	if len(subset.Records) > 0 && now.Sub(pool.UpdatedAt) > 24*time.Hour {
		subset.UpdatedAt = now
	}
	index := subset.Next(now)
	if index < 0 {
		return -1
	}
	return indices[index]
}

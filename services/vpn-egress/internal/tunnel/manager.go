// Package tunnel owns OpenVPN inside this container's network namespace only.
package tunnel

import (
	"bindnet/vpn-egress/internal/profiles"
	"bindnet/vpn-egress/internal/providers"
	"bindnet/vpn-egress/internal/selection"
	"bindnet/vpn-egress/internal/tunnel/egress"
	"bindnet/vpn-egress/internal/tunnel/routing"
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"net/http"
	"path/filepath"
	"sync"
	"time"
)

type Manager struct {
	mu                sync.Mutex
	pool              vpngate.Pool
	ready             bool
	blocked           bool
	current           int
	exitIP, lastError string
	verifiedAt        time.Time
	connectedAt       time.Time
	path              string
	rotate            chan string
	client            *http.Client
	lease             context.Context
	revoke            context.CancelFunc
	discover          func(context.Context) ([]vpngate.Server, error)
	refreshAfter      time.Time
	generation        uint64
	selection         *selection.Controller
	profiles          *profiles.Store
	dataRoot          string
	routing           routing.Config
	initialError      error
}

func New(path string) *Manager {
	return NewWorker(path, filepath.Dir(path), "tun0", routing.BaseMark, selection.Policy{Mode: "automatic"})
}

func NewWorker(path, dataRoot, device string, mark uint32, policy selection.Policy) *Manager {
	policy, policyError := policy.Normalize()
	config := routing.Config{Device: device, Mark: mark}
	pool := vpngate.Load(path)
	if len(pool.Records) == 0 {
		pool = vpngate.Load(filepath.Join(dataRoot, "pool.json"))
	}
	m := &Manager{pool: pool, path: path, dataRoot: dataRoot, routing: config,
		current: -1, rotate: make(chan string, 1), client: egress.HTTPClientFor(config),
		discover: func(ctx context.Context) ([]vpngate.Server, error) { return providers.DiscoverEnabled(ctx, dataRoot) }}
	m.initialError = config.Validate()
	if policyError != nil {
		m.initialError = policyError
	}
	m.selection = selection.NewFor(policy, m.Rotate)
	m.profiles = profiles.New(filepath.Join(dataRoot, "uploads"))
	m.reloadLocal()
	return m
}

func (m *Manager) Ready() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.ready && time.Since(m.verifiedAt) < time.Minute
}

func (m *Manager) Rotate(reason string) { m.rotateCurrent(0, reason) }

func (m *Manager) RotateGeneration(generation uint64, reason string) bool {
	return generation != 0 && m.rotateCurrent(generation, reason)
}

func (m *Manager) rotateCurrent(generation uint64, reason string) bool {
	m.mu.Lock()
	if generation != 0 && (!m.ready || m.generation != generation) {
		m.mu.Unlock()
		return false
	}
	m.ready, m.blocked = false, true
	if m.revoke != nil {
		m.revoke()
	}
	m.mu.Unlock()
	if m.selection != nil {
		m.selection.Invalidate()
	}
	select {
	case m.rotate <- reason:
	default:
	}
	return true
}

func (m *Manager) Client() *http.Client {
	return m.ClientFor(selection.Policy{Mode: "automatic"})
}

// Caller holds m.mu, keeping candidate indices aligned with m.pool.
func (m *Manager) nextCandidate() int {
	servers := make([]vpngate.Server, len(m.pool.Records))
	for i, record := range m.pool.Records {
		servers[i] = record.Server
	}
	filtered, err := providers.Filter(m.dataRoot, servers)
	if err != nil {
		m.lastError = err.Error()
	}
	allowed := map[vpngate.Server]bool{}
	for _, server := range filtered {
		allowed[server] = true
	}
	return m.selection.NextAllowed(m.pool, time.Now(), func(server vpngate.Server) bool { return allowed[server] })
}

func InstallFirewall() error { return routing.InstallFirewall() }

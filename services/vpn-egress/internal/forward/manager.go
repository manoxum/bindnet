package forward

import (
	"bindnet/vpn-egress/internal/selection"
	"context"
	"fmt"
	"sync"
	"time"
)

// Source reserva workers por politica (implementado por gateway.Pool).
type Source interface {
	Lease(ctx context.Context, policy selection.Policy) (Lease, error)
}

// SourceFunc adapta uma funcao a Source (main liga-a a gateway.Pool.Hold).
type SourceFunc func(ctx context.Context, policy selection.Policy) (Lease, error)

func (f SourceFunc) Lease(ctx context.Context, policy selection.Policy) (Lease, error) {
	return f(ctx, policy)
}

type Manager struct {
	mu      sync.Mutex
	source  Source
	run     Runner
	leases  map[string]Lease // por chave de politica
	applied map[string]int   // IP -> slot com regra instalada
}

func New(source Source) *Manager { return newManager(source, execRunner) }

func newManager(source Source, run Runner) *Manager {
	return &Manager{source: source, run: run, leases: map[string]Lease{}, applied: map[string]int{}}
}

// Apply recebe o estado desejado COMPLETO (idempotente, sem estado no chamador):
// reserva um worker por politica distinta, instala/atualiza/remove as regras de
// origem e devolve onde cada cliente ficou.
func (m *Manager) Apply(ctx context.Context, clients []Client) ([]Result, error) {
	if len(clients) > MaxClients {
		return nil, fmt.Errorf("clientes a mais (maximo %d)", MaxClients)
	}
	type entry struct {
		ip     string
		policy selection.Policy
		key    string
		err    string // cliente invalido: fica sem tunel, sem derrubar os outros
	}
	wanted := make([]entry, 0, len(clients))
	seen := map[string]bool{}
	for _, c := range clients {
		ip, err := parseClientIP(c.IP)
		if err != nil {
			return nil, err // IP invalido e erro de programacao do chamador
		}
		if seen[ip.String()] {
			return nil, fmt.Errorf("IP repetido: %s", ip)
		}
		seen[ip.String()] = true
		policy, err := c.Policy.Normalize()
		if err != nil {
			wanted = append(wanted, entry{ip: ip.String(), err: "politica invalida: " + err.Error()})
			continue
		}
		wanted = append(wanted, entry{ip.String(), policy, policy.Key(), ""})
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	failures := map[string]string{}
	inUse := map[string]bool{}
	for _, w := range wanted {
		if w.err != "" {
			continue
		}
		inUse[w.key] = true
		if lease := m.leases[w.key]; lease != nil && lease.Alive() {
			continue
		} else if lease != nil {
			lease.Release()
			delete(m.leases, w.key)
		}
		if failures[w.key] != "" {
			continue
		}
		reserve, cancel := context.WithTimeout(ctx, 3*time.Second)
		lease, err := m.source.Lease(reserve, w.policy)
		cancel()
		if err != nil {
			failures[w.key] = "sem tunel disponivel: " + err.Error()
			continue
		}
		m.leases[w.key] = lease
	}
	for key, lease := range m.leases {
		if !inUse[key] {
			lease.Release()
			delete(m.leases, key)
		}
	}
	results := make([]Result, 0, len(wanted))
	target := map[string]int{}
	for _, w := range wanted {
		result := Result{IP: w.ip, Slot: -1}
		if w.err != "" {
			result.Error = w.err
		} else if lease := m.leases[w.key]; lease != nil {
			result.Slot = lease.Slot()
			target[w.ip] = result.Slot
			status := lease.Status()
			result.Ready, _ = status["ready"].(bool)
			result.ExitIP, _ = status["exitIP"].(string)
			result.Country, _ = status["currentCountry"].(string)
			result.Generation, _ = status["generation"].(uint64)
		} else {
			result.Error = failures[w.key]
		}
		results = append(results, result)
	}
	ips := make([]string, 0, len(wanted))
	for _, w := range wanted {
		ips = append(ips, w.ip)
	}
	return results, m.syncRules(ctx, ips, target)
}

// syncRules instala a regra de prohibit ANTES da de lookup e so a apaga
// DEPOIS: em nenhum instante um cliente sem tunel tem saida direta. Clientes
// sem worker (target ausente) ficam so com prohibit.
func (m *Manager) syncRules(ctx context.Context, ips []string, target map[string]int) error {
	var first error
	keep := func(err error) {
		if err != nil && first == nil {
			first = err
		}
	}
	wantedSet := map[string]bool{}
	for _, ip := range ips {
		wantedSet[ip] = true
		old, had := m.applied[ip]
		slot, has := target[ip]
		if !had {
			keep(m.run(ctx, "ip", prohibitRule("add", ip)...))
			m.applied[ip] = -1
			old = -1
		}
		if has && slot != old {
			keep(m.run(ctx, "ip", lookupRule("add", ip, slot)...))
			if old >= 0 {
				_ = m.run(ctx, "ip", lookupRule("del", ip, old)...)
			}
			m.applied[ip] = slot
		}
		if !has && old >= 0 {
			_ = m.run(ctx, "ip", lookupRule("del", ip, old)...)
			m.applied[ip] = -1
		}
	}
	for ip, slot := range m.applied {
		if wantedSet[ip] {
			continue
		}
		if slot >= 0 {
			_ = m.run(ctx, "ip", lookupRule("del", ip, slot)...)
		}
		_ = m.run(ctx, "ip", prohibitRule("del", ip)...)
		delete(m.applied, ip)
	}
	return first
}

// Reset liberta workers e regras (paragem do servico).
func (m *Manager) Reset(ctx context.Context) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for key, lease := range m.leases {
		lease.Release()
		delete(m.leases, key)
	}
	Flush(ctx, m.run)
	m.applied = map[string]int{}
}

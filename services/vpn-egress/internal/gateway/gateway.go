// Package gateway assigns each VPN policy an independent, bounded tunnel worker.
package gateway

import (
	"bindnet/vpn-egress/internal/catalog"
	"bindnet/vpn-egress/internal/gateway/checks"
	"bindnet/vpn-egress/internal/gateway/slots"
	"bindnet/vpn-egress/internal/profiles"
	"bindnet/vpn-egress/internal/selection"
	"bindnet/vpn-egress/internal/tunnel"
	"context"
	"path/filepath"
)

const MaxWorkers = slots.MaxWorkers

// Pool junta os slots dos tuneis, o catalogo, os perfis importados e os testes.
type Pool struct {
	*slots.Pool
	ctx      context.Context
	profiles *profiles.Store
	catalog  *catalog.Store
	tests    *checks.Queue
}

// New nao liga nenhum tunel: cada politica recebe o seu worker so quando algo o pede
// (assim uma instalacao sem VPN nunca contacta relays publicos). A full pool only retires idle workers, after their processes terminate.
func New(ctx context.Context, dataRoot string, maxWorkers int) *Pool {
	p := newPool(ctx, dataRoot, maxWorkers, func(path, root, device string, mark uint32, policy selection.Policy) slots.Worker {
		return tunnel.NewWorker(path, root, device, mark, policy)
	})
	go p.reapExpiredProfiles()
	return p
}

func newPool(ctx context.Context, root string, limit int, create slots.Factory) *Pool {
	p := &Pool{Pool: slots.New(ctx, root, limit, create), ctx: ctx, profiles: profiles.New(filepath.Join(root, "uploads"))}
	p.catalog = catalog.New(root)
	p.tests = checks.New(ctx, p.Pool, p.profiles, p.catalog)
	p.catalog.OnDiscovered(p.tests.AddDiscovered)
	return p
}

func (p *Pool) ProfileStore() *profiles.Store { return p.profiles }

// QueueTests agenda testes de servidores e devolve quantos entraram na fila.
func (p *Pool) QueueTests(ids []string) int { return p.tests.Add(ids) }

// TestProgress devolve o estado do lote atual.
func (p *Pool) TestProgress() catalog.TestProgress { return p.tests.Progress() }

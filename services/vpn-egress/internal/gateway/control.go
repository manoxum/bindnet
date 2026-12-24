package gateway

import (
	"bindnet/vpn-egress/internal/catalog"
	"bindnet/vpn-egress/internal/profiles"
	"bindnet/vpn-egress/internal/providers"
	"context"
)

// profileRow e um perfil importado com o estado do seu teste na fila.
type profileRow struct {
	profiles.Metadata
	Testing bool `json:"testing,omitempty"`
	Queued  bool `json:"queued,omitempty"`
}

func (p *Pool) Overview() (map[string]any, error) {
	status := p.snapshot()
	providerRows, err := p.catalog.Providers()
	if err != nil {
		return nil, err
	}
	profiles, err := p.profiles.List()
	if err != nil {
		return nil, err
	}
	servers := p.catalog.Servers(status)
	for i := range servers {
		servers[i].Testing, servers[i].Queued = p.testState(servers[i].ID)
	}
	profileRows := make([]profileRow, 0, len(profiles))
	for _, profile := range profiles {
		row := profileRow{Metadata: profile}
		row.Testing, row.Queued = p.testState(profile.ID)
		profileRows = append(profileRows, row)
	}
	countries := []map[string]string{}
	seen := map[string]bool{}
	add := func(country string) {
		if country != "" && !seen[country] {
			countries = append(countries, map[string]string{"code": country})
			seen[country] = true
		}
	}
	for _, server := range servers {
		add(server.Country)
	}
	for _, profile := range profiles {
		add(profile.Country)
	}
	return map[string]any{"status": summarize(status), "providers": providerRows, "servers": servers, "profiles": profileRows, "countries": countries, "tests": p.TestProgress()}, nil
}

func (p *Pool) ServerExists(id string) bool { return p.catalog.ServerExists(id, p.snapshot()) }

func (p *Pool) SetProvider(id string, enabled bool) (providers.Metadata, error) {
	return p.catalog.SetProvider(id, enabled)
}

func (p *Pool) RefreshProviders(ctx context.Context) error { return p.catalog.Refresh(ctx) }

func (p *Pool) RetryServer(id string) (bool, error) {
	found, err := p.catalog.Retry(id)
	if err != nil {
		return false, err
	}
	if found && p.catalog.ServerExists(id, nil) {
		p.QueueTests([]string{id}) // «Repetir» testa o servidor, não só retira a espera
	}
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
	return found, nil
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

// StartDiscovery e Discovery: descoberta em segundo plano e o seu estado.
func (p *Pool) StartDiscovery() catalog.Job {
	job := p.catalog.StartDiscovery(p.ctx)
	job.Tests = p.TestProgress()
	return job
}
func (p *Pool) Discovery() catalog.Job {
	job := p.catalog.Discovery()
	job.Tests = p.TestProgress()
	return job
}

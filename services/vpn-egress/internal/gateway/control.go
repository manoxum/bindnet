package gateway

import (
	"bindnet/vpn-egress/internal/catalog"
	"bindnet/vpn-egress/internal/gateway/slots"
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
	status := p.Snapshot()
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
		servers[i].Testing, servers[i].Queued = p.tests.State(servers[i].ID)
	}
	profileRows := make([]profileRow, 0, len(profiles))
	for _, profile := range profiles {
		row := profileRow{Metadata: profile}
		row.Testing, row.Queued = p.tests.State(profile.ID)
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
	return map[string]any{"status": slots.Summarize(status), "providers": providerRows, "servers": servers, "profiles": profileRows, "countries": countries, "tests": p.TestProgress()}, nil
}

func (p *Pool) ServerExists(id string) bool { return p.catalog.ServerExists(id, p.Snapshot()) }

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
	return p.RetryCandidate(id) || found, nil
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

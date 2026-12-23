package catalog

import (
	"bindnet/vpn-egress/internal/providers"
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"sync"
	"time"
)

// Step e o estado de um provedor dentro da descoberta.
type Step struct {
	ID    string `json:"id"`
	State string `json:"state"` // running | done | error
	Count int    `json:"count"`
	Error string `json:"error,omitempty"`
}

// Job e a descoberta de servidores em segundo plano. Sobrevive a quem a
// pediu: o painel so a consulta (GET /vpn/discovery).
type Job struct {
	State      string    `json:"state"` // idle | running | done | error
	StartedAt  time.Time `json:"startedAt"`
	FinishedAt time.Time `json:"finishedAt"`
	Steps      []Step    `json:"steps"`
	Servers    int       `json:"servers"`
	Error      string    `json:"error,omitempty"`
	// Tests e o progresso dos testes em segundo plano (preenchido pelo gateway).
	Tests TestProgress `json:"tests"`
}

// TestProgress e o lote de testes de servidores: Batch muda quando um lote novo
// arranca (o painel usa-o para abrir uma operacao nova).
type TestProgress struct {
	Running bool `json:"running"`
	Batch   int  `json:"batch"`
	Done    int  `json:"done"`
	Total   int  `json:"total"`
}

type jobState struct {
	mu  sync.Mutex
	job Job
}

func (j *jobState) snapshot() Job {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := j.job
	if out.State == "" {
		out.State = "idle"
	}
	out.Steps = append([]Step(nil), j.job.Steps...)
	return out
}

func (j *jobState) step(id, state string, count int, err error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	row := Step{ID: id, State: state, Count: count}
	if err != nil {
		row.Error = err.Error()
	}
	for i := range j.job.Steps {
		if j.job.Steps[i].ID == id {
			j.job.Steps[i] = row
			return
		}
	}
	j.job.Steps = append(j.job.Steps, row)
}

// Discovery devolve o estado atual da descoberta.
func (s *Store) Discovery() Job { return s.jobs.snapshot() }

// StartDiscovery arranca a descoberta em segundo plano (no maximo uma de cada
// vez; pedir de novo enquanto corre devolve a mesma) e devolve o estado.
func (s *Store) StartDiscovery(parent context.Context) Job {
	s.jobs.mu.Lock()
	if s.jobs.job.State == "running" {
		s.jobs.mu.Unlock()
		return s.jobs.snapshot()
	}
	s.jobs.job = Job{State: "running", StartedAt: time.Now(), Steps: []Step{}}
	s.jobs.mu.Unlock()
	go s.runDiscovery(parent)
	return s.jobs.snapshot()
}

func (s *Store) runDiscovery(ctx context.Context) {
	servers, err := s.discoverProgress(ctx, s.root, s.jobs.step)
	if err == nil {
		err = s.merge(servers)
	}
	s.jobs.mu.Lock()
	defer s.jobs.mu.Unlock()
	s.jobs.job.FinishedAt = time.Now()
	if err != nil {
		s.jobs.job.State, s.jobs.job.Error = "error", err.Error()
		return
	}
	s.jobs.job.State, s.jobs.job.Servers = "done", len(servers)
	if hook := s.afterDiscovery; hook != nil {
		go hook() // fora do trinco: a descoberta pedida pelo operador agenda os testes
	}
}

func defaultProgress(ctx context.Context, root string, progress providers.Progress) ([]vpngate.Server, error) {
	return providers.DiscoverProgress(ctx, root, progress)
}

package catalog

import (
	"bindnet/vpn-egress/internal/providers"
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"errors"
	"testing"
	"time"
)

func waitJob(t *testing.T, s *Store, state string) Job {
	t.Helper()
	for i := 0; i < 200; i++ {
		if job := s.Discovery(); job.State == state {
			return job
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("a descoberta nao chegou a %q: %+v", state, s.Discovery())
	return Job{}
}

func TestDiscoveryRunsInBackgroundWithPerProviderSteps(t *testing.T) {
	s := New(t.TempDir())
	release := make(chan struct{})
	s.discoverProgress = func(_ context.Context, _ string, progress providers.Progress) ([]vpngate.Server, error) {
		progress("vpngate", "running", 0, nil)
		progress("vpnbook", "running", 0, nil)
		<-release
		progress("vpngate", "done", 1, nil)
		progress("vpnbook", "error", 0, errors.New("lento"))
		return []vpngate.Server{{ID: "a", IP: "203.0.113.5", Port: "1194", Protocol: "udp", Country: "JP", Profile: "client\nremote 203.0.113.5 1194\n"}}, nil
	}
	if s.Discovery().State != "idle" {
		t.Fatal("estado inicial deve ser idle")
	}
	first := s.StartDiscovery(context.Background())
	if first.State != "running" {
		t.Fatalf("devia estar a correr: %+v", first)
	}
	if again := s.StartDiscovery(context.Background()); again.StartedAt != first.StartedAt {
		t.Fatal("pedir de novo enquanto corre nao deve arrancar outra")
	}
	close(release)
	job := waitJob(t, s, "done")
	if len(job.Steps) != 2 || job.Steps[0].Count != 1 || job.Steps[1].State != "error" || job.Servers != 1 {
		t.Fatalf("passos: %+v", job)
	}
}

func TestDiscoveryFailureIsReported(t *testing.T) {
	s := New(t.TempDir())
	s.discoverProgress = func(context.Context, string, providers.Progress) ([]vpngate.Server, error) {
		return nil, errors.New("sem rede")
	}
	s.StartDiscovery(context.Background())
	if job := waitJob(t, s, "error"); job.Error != "sem rede" || job.FinishedAt.IsZero() {
		t.Fatalf("%+v", job)
	}
}

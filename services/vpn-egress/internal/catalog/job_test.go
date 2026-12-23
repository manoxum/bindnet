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

func TestDiscoveryHookRunsAfterSuccessAndPendingSkipsFreshTests(t *testing.T) {
	s := New(t.TempDir())
	s.discoverProgress = func(context.Context, string, providers.Progress) ([]vpngate.Server, error) {
		return []vpngate.Server{
			{ID: "a", IP: "203.0.113.5", Port: "1194", Protocol: "udp", Country: "JP", Score: 9, Profile: "client\nremote 203.0.113.5 1194\n"},
			{ID: "b", IP: "203.0.113.6", Port: "1194", Protocol: "udp", Country: "JP", Score: 5, Profile: "client\nremote 203.0.113.6 1194\n"},
		}, nil
	}
	fired := make(chan struct{}, 1)
	s.OnDiscovered(func() { fired <- struct{}{} })
	s.StartDiscovery(context.Background())
	waitJob(t, s, "done")
	select {
	case <-fired:
	case <-time.After(time.Second):
		t.Fatal("o gancho pos-descoberta não correu")
	}
	now := time.Now()
	if ids := s.Pending(10, time.Hour, now); len(ids) != 2 || ids[0] != "a" {
		t.Fatalf("por testar = %v, esperava a (melhor) e b", ids)
	}
	if ok, err := s.RecordTest("a", true, "", now); !ok || err != nil {
		t.Fatalf("RecordTest a: ok=%v err=%v", ok, err)
	}
	if ids := s.Pending(10, time.Hour, now); len(ids) != 1 || ids[0] != "b" {
		t.Fatalf("depois de testar a, por testar = %v", ids)
	}
	if ids := s.Pending(1, time.Hour, now.Add(2*time.Hour)); len(ids) != 1 {
		t.Fatalf("um teste antigo deve voltar à fila: %v", ids)
	}
	if ok, _ := s.RecordTest("desconhecido", true, "", now); ok {
		t.Fatal("RecordTest de um ID desconhecido não deve gravar")
	}
}

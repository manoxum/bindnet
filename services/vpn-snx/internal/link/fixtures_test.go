package link

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"bindnet/vpn-snx/internal/client"
)

type fakeDialer struct {
	mu    sync.Mutex
	calls int
	up    bool
	fail  func(client.Target) error
}

func (f *fakeDialer) Connect(_ context.Context, target client.Target) (client.Session, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.fail != nil {
		if err := f.fail(target); err != nil {
			return client.Session{}, err
		}
	}
	f.up = true
	return client.Session{OfficeIP: "172.16.1.1"}, nil
}

func (f *fakeDialer) Disconnect() { f.drop() }

func (f *fakeDialer) drop() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.up = false
}

func (f *fakeDialer) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func (f *fakeDialer) tunnel(context.Context) *Tunnel {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.up {
		return nil
	}
	return &Tunnel{Device: "tunsnx", Networks: []string{"10.20.0.0/16"}}
}

func start(t *testing.T, dialer *fakeDialer) *Supervisor {
	s := New(filepath.Join(t.TempDir(), "d", "snx.json"), dialer, func() {})
	s.tunnel, s.reach = dialer.tunnel, func(context.Context, Config) error { return nil }
	s.watch, s.pause = time.Millisecond, func(int) time.Duration { return time.Millisecond }
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); s.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-done })
	return s
}

func wait(t *testing.T, s *Supervisor, state string) Status {
	t.Helper()
	for range 2000 {
		if status := s.Status(); status.State == state {
			return status
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("esperava %s: %+v", state, s.Status())
	return Status{}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

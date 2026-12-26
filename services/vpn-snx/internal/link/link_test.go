package link

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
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

func TestLifecycle(t *testing.T) {
	dialer := &fakeDialer{fail: func(target client.Target) error {
		if target.Trusted != "AA" {
			return &client.UntrustedError{Fingerprint: "AA"}
		}
		return nil
	}}
	s := start(t, dialer)
	wait(t, s, StateUnset)
	if s.Enable(true) == nil {
		t.Fatal("sem configuracao nao liga")
	}
	must(t, s.Configure("vpn.exemplo", "ana", "segredo"))
	wait(t, s, StateOff)
	must(t, s.Enable(true))
	if got := wait(t, s, StateTrust); got.Fingerprint != "AA" {
		t.Fatalf("%+v", got)
	}
	if s.Trust("BB") == nil {
		t.Fatal("so se confirma o que esta a espera")
	}
	must(t, s.Trust("AA"))
	got := wait(t, s, StateConnected)
	if strings.Join(got.Networks, ",") != "10.20.0.0/16" || got.Session.OfficeIP == "" || got.Since == nil {
		t.Fatalf("%+v", got)
	}
	if data, _ := json.Marshal(got); strings.Contains(string(data), "segredo") {
		t.Fatal("a senha saiu no estado")
	}
	if info, err := os.Stat(s.store.path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatal(info, err)
	}
	// O tunel cai: volta a ligar sozinho.
	calls := dialer.count()
	dialer.drop()
	for range 2000 {
		if dialer.count() > calls {
			break
		}
		time.Sleep(time.Millisecond)
	}
	wait(t, s, StateConnected)
	must(t, s.Enable(false))
	if got := wait(t, s, StateOff); len(got.Networks) != 0 {
		t.Fatalf("%+v", got)
	}
	if New(s.store.path, dialer, nil).config.Trusted != "AA" {
		t.Fatal("a confirmacao tem de sobreviver a um reinicio")
	}
	must(t, s.Forget())
	if wait(t, s, StateUnset); s.store.load() != (Config{}) {
		t.Fatal("ficaram credenciais")
	}
}

func TestDoesNotInsistWithABadPassword(t *testing.T) {
	for name, c := range map[string]struct {
		err  error
		want int
	}{"recusada": {&client.RefusedError{Reason: "senha errada"}, 1}, "sem explicacao": {errors.New("abortou"), untested}} {
		dialer := &fakeDialer{fail: func(client.Target) error { return c.err }}
		s := start(t, dialer)
		must(t, s.Configure("g", "ana", "x"))
		must(t, s.Enable(true))
		wait(t, s, StateFailed)
		time.Sleep(30 * time.Millisecond)
		if got := dialer.count(); got != c.want {
			t.Errorf("%s: %d tentativas, esperava %d", name, got, c.want)
		}
	}
}

func TestUnreachableGatewayCostsNoAttempts(t *testing.T) {
	dialer := &fakeDialer{}
	s := start(t, dialer)
	var mu sync.Mutex
	tries := 0
	s.mu.Lock()
	s.reach = func(context.Context, Config) error {
		mu.Lock()
		defer mu.Unlock()
		if tries++; tries < 8 {
			return errors.New("sem rede")
		}
		return nil
	}
	s.mu.Unlock()
	must(t, s.Configure("g", "ana", "x"))
	must(t, s.Enable(true))
	wait(t, s, StateConnected)
	if dialer.count() != 1 {
		t.Fatal(dialer.count())
	}
}

func TestConfigChange(t *testing.T) {
	old := Config{Server: "g", Username: "ana", Password: "x", Trusted: "AA", Enabled: true}
	if got, err := old.change("g", "rui", ""); err != nil || got.Password != "x" || got.Trusted != "AA" || got.Username != "rui" || !got.Enabled {
		t.Fatal(got, err)
	}
	if _, err := old.change("outro", "ana", ""); err == nil {
		t.Fatal("a senha guardada nunca vai para outro gateway")
	}
	if got, err := old.change("outro:4443", "ana", "y"); err != nil || got.Trusted != "" || got.Port != 4443 {
		t.Fatal(got, err)
	}
	for _, bad := range [][3]string{{"-d", "a", "x"}, {"g h", "a", "x"}, {"g:0", "a", "x"}, {"::1", "a", "x"}, {"g", "-c", "x"}, {"g", "a b", "x"}, {"g", "", "x"}, {"", "a", "x"}, {"g", "a", "x\ny"}} {
		if _, err := (Config{}).change(bad[0], bad[1], bad[2]); err == nil {
			t.Errorf("devia recusar %q", bad)
		}
	}
}

func TestTunnelFrom(t *testing.T) {
	var routes []route
	must(t, json.Unmarshal([]byte(`[{"dst":"default","gateway":"10.91.0.1","dev":"eth0"},{"dst":"10.91.0.0/24","dev":"eth0"},
		{"dst":"172.16.10.6","dev":"tunsnx"},{"dst":"10.20.0.0/16","dev":"tunsnx"},{"dst":"10.20.0.0/16","dev":"tunsnx"},{"dst":"default","dev":"tunsnx"},{"dst":"0.0.0.0/1","dev":"tunsnx"}]`), &routes))
	got := tunnelFrom(routes)
	if got.Device != "tunsnx" || strings.Join(got.Networks, " ") != "10.20.0.0/16 172.16.10.6/32" || strings.Join(got.Skipped, " ") != "default 0.0.0.0/1" {
		t.Fatalf("%+v", got)
	}
	if tunnelFrom(routes[:2]) != nil {
		t.Fatal("sem tunel")
	}
}

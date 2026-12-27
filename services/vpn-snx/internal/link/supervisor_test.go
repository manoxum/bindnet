package link

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"bindnet/vpn-snx/internal/client"
)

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

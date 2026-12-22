package tunnel

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRotationCancelsOriginBeforeAnotherTunnelCanBeUsed(t *testing.T) {
	lease, revoke := context.WithCancel(context.Background())
	defer revoke()
	started := make(chan struct{})
	m := &Manager{ready: true, lease: lease, revoke: revoke, verifiedAt: time.Now(), rotate: make(chan string, 1)}
	m.client = &http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		close(started)
		<-r.Context().Done()
		return nil, r.Context().Err()
	})}
	req, _ := http.NewRequest("GET", "https://origin.example", nil)
	done := make(chan error, 1)
	go func() { _, err := m.Client().Do(req); done <- err }()
	<-started
	m.Rotate("blocked")
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("old origin request survived rotation")
	}
	if _, err := m.Client().Do(req); err == nil {
		t.Fatal("unverified generation accepted request")
	}
}

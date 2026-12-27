package tunnel

import (
	"bindnet/vpn-egress/internal/tunnel/routing"
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func TestStaleOrRotatingTunnelCannotAuthorizeTraffic(t *testing.T) {
	m := New(t.TempDir() + "/pool.json")
	m.ready = true
	m.verifiedAt = time.Now().Add(-2 * time.Minute)
	if m.Ready() {
		t.Fatal("stale health authorized target")
	}
	m.verifiedAt = time.Now()
	if !m.Ready() {
		t.Fatal("fresh health rejected")
	}
	m.Rotate("blocked")
	if m.Ready() {
		t.Fatal("rotation left egress enabled")
	}
	if !strings.Contains(routing.Firewall(), `meta mark 0x5745 oifname != "tun0" reject`) {
		t.Fatal("kill switch does not bind origin traffic to tunnel")
	}
}

type probeTransport func(*http.Request) (*http.Response, error)

func (f probeTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestIndependentHTTPSProbeRecoversFromSingleEndpointFailure(t *testing.T) {
	m := New(t.TempDir() + "/pool.json")
	m.pool.Records = []vpngate.Record{{}}
	calls := 0
	m.client = &http.Client{Transport: probeTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Hostname() == "www.cloudflare.com" {
			return nil, errors.New("isolated public probe timeout")
		}
		if r.URL.String() != "https://api.ipify.org" {
			t.Fatal("unexpected health destination")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("8.8.8.8\n")), Header: http.Header{}}, nil
	})}
	if err := m.verify(context.Background(), 0, netip.MustParseAddr("9.9.9.9")); err != nil || !m.Ready() || calls != 2 {
		t.Fatal("a single failed endpoint discarded a working VPN", err, m.Ready(), calls)
	}
}

func TestFailedProbesNeverAuthorizeOriginTraffic(t *testing.T) {
	m := New(t.TempDir() + "/pool.json")
	m.client = &http.Client{Transport: probeTransport(func(r *http.Request) (*http.Response, error) {
		return nil, errors.New("unreachable")
	})}
	if err := m.verify(context.Background(), 0, netip.MustParseAddr("9.9.9.9")); err == nil || m.Ready() {
		t.Fatal("failed public probes authorized source access")
	}
}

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

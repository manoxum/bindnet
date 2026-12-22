package tunnel

import (
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"strings"
	"testing"
)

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

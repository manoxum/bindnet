package tunnel

import (
	"bindnet/vpn-egress/internal/tunnel/routing"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestHealthProbeRequiresPublicExitAndSuccessfulHTTP(t *testing.T) {
	for _, test := range []struct {
		body   string
		status int
		valid  bool
	}{{"fl=foo\nip=8.8.8.8\n", 200, true}, {"ip=127.0.0.1\n", 200, false}, {"<html>challenge</html>", 200, false}, {"ip=8.8.8.8", 403, false}} {
		_, err := traceIP(&http.Response{StatusCode: test.status, Body: io.NopCloser(strings.NewReader(test.body))})
		if (err == nil) != test.valid {
			t.Fatal(test, err)
		}
	}
}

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

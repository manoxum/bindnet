package tunnel

import (
	"bindnet/vpn-egress/internal/selection"
	"bindnet/vpn-egress/internal/tunnel/routing"
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func readyWorker(t *testing.T, slot int, country string) (*Manager, selection.Policy) {
	t.Helper()
	policy := selection.Policy{Mode: "countries", Countries: []string{country}}
	root := t.TempDir()
	m := NewWorker(filepath.Join(root, "workers", strconv.Itoa(slot), "pool.json"), root,
		"tun"+strconv.Itoa(slot), uint32(routing.BaseMark+slot), policy)
	m.pool.Records = []vpngate.Record{{Server: vpngate.Server{Country: country}}}
	m.client.Transport = transport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("ip=8.8.8.8"))}, nil
	})
	if err := m.verify(t.Context(), 0, netip.MustParseAddr("9.9.9.9")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.invalidate)
	return m, policy
}

func TestConcurrentDifferentPoliciesKeepTheirOwnConnectionsAndGenerations(t *testing.T) {
	a, pa := readyWorker(t, 0, "US")
	b, pb := readyWorker(t, 1, "CA")
	if a.generation == b.generation {
		t.Fatal("different workers reused generation identities")
	}
	startedA, startedB := make(chan struct{}), make(chan struct{})
	releaseB := make(chan struct{})
	a.client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		close(startedA)
		<-r.Context().Done()
		return nil, r.Context().Err()
	})
	b.client.Transport = transport(func(r *http.Request) (*http.Response, error) {
		close(startedB)
		select {
		case <-r.Context().Done():
			return nil, r.Context().Err()
		case <-releaseB:
			return &http.Response{StatusCode: 200, Header: http.Header{"X-Vpn-Generation": {"untrusted"}}, Body: io.NopCloser(strings.NewReader("CA"))}, nil
		}
	})
	req, _ := http.NewRequestWithContext(t.Context(), "GET", "https://origin.example", nil)
	doneA, doneB := make(chan error, 1), make(chan error, 1)
	go func() { _, err := a.ClientFor(pa).Do(req); doneA <- err }()
	go func() {
		res, err := b.ClientFor(pb).Do(req)
		if err == nil {
			defer res.Body.Close()
			if res.Header.Get("X-VPN-Generation") != strconv.FormatUint(b.generation, 10) {
				err = errors.New("provider spoofed the chosen generation")
			}
		}
		doneB <- err
	}()
	<-startedA
	<-startedB // A live origin connection cannot prevent B from starting.
	if a.RotateGeneration(b.generation, "stale feedback") || !a.RotateGeneration(a.generation, "origin blocked this VPN exit") {
		t.Fatal("rotation did not require this worker's exact generation")
	}
	var attributed interface{ VPNGeneration() uint64 }
	if err := <-doneA; !errors.Is(err, context.Canceled) || !errors.As(err, &attributed) || attributed.VPNGeneration() != a.generation {
		t.Fatal("failed origin lost its selected generation", err)
	}
	if !b.Ready() {
		t.Fatal("rotating one policy revoked another")
	}
	close(releaseB)
	if err := <-doneB; err != nil {
		t.Fatal("other worker's in-flight request was interrupted", err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	req, _ = http.NewRequestWithContext(ctx, "GET", "https://origin.example", nil)
	if _, err := b.ClientFor(pa).Do(req); err == nil || errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("a worker accepted or waited for a different immutable policy", err)
	}
}

func TestWorkerProfileCannotReuseSharedAuthOrChangeMainRoutes(t *testing.T) {
	legacy := "client\ndev tun0\nredirect-gateway def1\nauth-user-pass /run/vpn/auth\n<ca>\ncertificate\n</ca>\n"
	for slot := range 2 {
		device := "tun" + strconv.Itoa(slot)
		profile := workerProfile(legacy, device, "/run/vpn/"+device)
		if strings.Contains(profile, "redirect-gateway") || !strings.Contains(profile, "route-noexec\n") ||
			!strings.Contains(profile, "dev "+device+"\n") || !strings.Contains(profile, "auth-user-pass /run/vpn/"+device+"/auth\n") ||
			!strings.Contains(profile, "<ca>\ncertificate\n</ca>\n") {
			t.Fatal("worker configuration leaked paths, routes or changed inline credentials", profile)
		}
	}
}

func TestWorkerSeedsLegacyHealthWithoutWritingOrRenamingIt(t *testing.T) {
	root := t.TempDir()
	legacy := vpngate.Pool{UpdatedAt: time.Now(), Records: []vpngate.Record{{
		Server: vpngate.Server{IP: "8.8.8.8", Country: "CA"}, Failures: 3, RetryAt: time.Now().Add(time.Hour),
	}}}
	if err := legacy.Save(filepath.Join(root, "pool.json")); err != nil {
		t.Fatal(err)
	}
	m := NewWorker(filepath.Join(root, "workers", "slot-1", "pool.json"), root, "tun1", routing.BaseMark+1,
		selection.Policy{Mode: "countries", Countries: []string{"CA"}})
	if len(m.pool.Records) != 1 || m.pool.Records[0].Failures != 3 || m.Ready() {
		t.Fatal("legacy measured history was discarded or trusted as a verified live tunnel")
	}
}

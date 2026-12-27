// Package slotstest da workers VPN falsos aos testes dos slots.
package slotstest

import (
	"bindnet/vpn-egress/internal/selection"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type FakeWorker struct {
	policy             selection.Policy
	Device, Path, Root string
	Mark               uint32
	Gen                uint64
	Rotated            atomic.Int32
	entered            chan string
	proceed            <-chan struct{}
	stop               <-chan struct{}
	Stopped            chan struct{}
}

func (w *FakeWorker) Run(ctx context.Context) {
	<-ctx.Done()
	if w.stop != nil {
		<-w.stop
	}
	close(w.Stopped)
}
func (w *FakeWorker) ClientFor(policy selection.Policy) *http.Client {
	return &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if policy.Key() != w.policy.Key() {
			return nil, fmt.Errorf("wrong policy")
		}
		if w.entered != nil {
			w.entered <- policy.Key()
		}
		if w.proceed != nil {
			select {
			case <-w.proceed:
			case <-req.Context().Done():
				return nil, req.Context().Err()
			}
		}
		return &http.Response{StatusCode: 200, Header: http.Header{"X-Worker": {w.Device}},
			Body: io.NopCloser(strings.NewReader(policy.Key()))}, nil
	})}
}
func (w *FakeWorker) DialFor(ctx context.Context, policy selection.Policy, _ string) (net.Conn, error) {
	if policy.Key() != w.policy.Key() {
		return nil, fmt.Errorf("wrong policy")
	}
	left, right := net.Pipe()
	go func() { defer right.Close(); _, _ = io.Copy(io.Discard, right) }()
	return left, nil
}
func (w *FakeWorker) Status() map[string]any {
	return map[string]any{"ready": true, "generation": w.Gen, "exitIP": w.Device, "servers": []map[string]any{}}
}
func (w *FakeWorker) RotateGeneration(gen uint64, _ string) bool {
	if gen != w.Gen {
		return false
	}
	w.Rotated.Add(1)
	return true
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type Fleet struct {
	mu      sync.Mutex
	rows    []*FakeWorker
	Entered chan string
	Proceed <-chan struct{}
	Stop    <-chan struct{}
}

func (f *Fleet) Create(path, root, device string, mark uint32, policy selection.Policy) *FakeWorker {
	f.mu.Lock()
	defer f.mu.Unlock()
	w := &FakeWorker{policy: policy, Path: path, Root: root, Device: device, Mark: mark,
		Gen: uint64(len(f.rows) + 1), entered: f.Entered, proceed: f.Proceed, stop: f.Stop, Stopped: make(chan struct{})}
	f.rows = append(f.rows, w)
	return w
}
func (f *Fleet) Workers() []*FakeWorker {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]*FakeWorker(nil), f.rows...)
}
func Request(t *testing.T, p interface {
	ClientFor(selection.Policy) *http.Client
}, policy selection.Policy) *http.Response {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	t.Cleanup(cancel)
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://origin.example/resource", nil)
	res, err := p.ClientFor(policy).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

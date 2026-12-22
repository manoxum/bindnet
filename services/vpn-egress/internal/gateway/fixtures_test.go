package gateway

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

type fakeWorker struct {
	policy             selection.Policy
	device, path, root string
	mark               uint32
	gen                uint64
	rotated            atomic.Int32
	entered            chan string
	proceed            <-chan struct{}
	stop               <-chan struct{}
	stopped            chan struct{}
}

func (w *fakeWorker) Run(ctx context.Context) {
	<-ctx.Done()
	if w.stop != nil {
		<-w.stop
	}
	close(w.stopped)
}
func (w *fakeWorker) ClientFor(policy selection.Policy) *http.Client {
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
		return &http.Response{StatusCode: 200, Header: http.Header{"X-Worker": {w.device}},
			Body: io.NopCloser(strings.NewReader(policy.Key()))}, nil
	})}
}
func (w *fakeWorker) DialFor(ctx context.Context, policy selection.Policy, _ string) (net.Conn, error) {
	if policy.Key() != w.policy.Key() {
		return nil, fmt.Errorf("wrong policy")
	}
	left, right := net.Pipe()
	go func() { defer right.Close(); _, _ = io.Copy(io.Discard, right) }()
	return left, nil
}
func (w *fakeWorker) Status() map[string]any {
	return map[string]any{"ready": true, "generation": w.gen, "exitIP": w.device, "servers": []map[string]any{}}
}
func (w *fakeWorker) RotateGeneration(gen uint64, _ string) bool {
	if gen != w.gen {
		return false
	}
	w.rotated.Add(1)
	return true
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type factoryLog struct {
	mu      sync.Mutex
	rows    []*fakeWorker
	entered chan string
	proceed <-chan struct{}
	stop    <-chan struct{}
}

func (f *factoryLog) create(path, root, device string, mark uint32, policy selection.Policy) worker {
	f.mu.Lock()
	defer f.mu.Unlock()
	w := &fakeWorker{policy: policy, path: path, root: root, device: device, mark: mark,
		gen: uint64(len(f.rows) + 1), entered: f.entered, proceed: f.proceed, stop: f.stop, stopped: make(chan struct{})}
	f.rows = append(f.rows, w)
	return w
}
func (f *factoryLog) workers() []*fakeWorker {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]*fakeWorker(nil), f.rows...)
}
func testPool(t *testing.T, limit int, f *factoryLog) *Pool {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	return newPool(ctx, t.TempDir(), limit, f.create)
}
func request(t *testing.T, p *Pool, policy selection.Policy) *http.Response {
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

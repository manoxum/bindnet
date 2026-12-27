package relay

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"bindnet/backend/internal/files/storage"
)

// owner simula a aba dona: serve cada pedido "pull" com blocos de 1000 bytes.
func owner(t *testing.T, svc *Service, clientID string, contents map[int][]byte) {
	t.Helper()
	ch, _ := svc.relay.Attach(clientID)
	go func() {
		for ev := range ch {
			data := contents[ev.Entry]
			tr := svc.relay.Transfer(ev.Transfer)
			go func() {
				for off := ev.Start; off < ev.End; off += 1000 {
					end := min(off+1000, ev.End)
					if err := svc.relay.Push(context.Background(), tr, off, data[off:end]); err != nil {
						return
					}
				}
			}()
		}
	}()
}

func relayServer(svc *Service) *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/files/r/{token}", relayLink(svc, false))
	mux.HandleFunc("GET /api/files/r/{token}/{name...}", relayLink(svc, false))
	return httptest.NewServer(mux)
}

func get(t *testing.T, url, rng string) (*http.Response, []byte) {
	t.Helper()
	req, _ := http.NewRequest("GET", url, nil)
	if rng != "" {
		req.Header.Set("Range", rng)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp, body
}

func newTestService() *Service { return NewService(&storage.Service{}) }

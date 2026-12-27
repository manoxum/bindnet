package management

import (
	"bindnet/vpn-egress/internal/catalog"
	"bindnet/vpn-egress/internal/providers"
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
)

type managementStub struct {
	store      *catalog.Store
	workerID   string
	generation uint64
	actions    int
}

func (g *managementStub) Status() map[string]any { return map[string]any{"generation": uint64(1)} }
func (g *managementStub) Overview() (map[string]any, error) {
	rows, err := g.store.Providers()
	return map[string]any{"status": g.Status(), "providers": rows, "servers": g.store.Servers(g.Status())}, err
}
func (g *managementStub) SetProvider(id string, enabled bool) (providers.Metadata, error) {
	return g.store.SetProvider(id, enabled)
}
func (g *managementStub) RefreshProviders(ctx context.Context) error { return g.store.Refresh(ctx) }
func (g *managementStub) RetryServer(id string) (bool, error)        { return g.store.Retry(id) }
func (g *managementStub) ServerExists(id string) bool                { return g.store.ServerExists(id, g.Status()) }
func (g *managementStub) ManageWorker(id, action string, generation uint64) bool {
	if id != g.workerID || generation != g.generation {
		return false
	}
	g.actions++
	return true
}

func call(g *managementStub, method, path string, data any) *httptest.ResponseRecorder {
	body, _ := json.Marshal(data)
	r := httptest.NewRequest(method, path, strings.NewReader(string(body)))
	w := httptest.NewRecorder()
	Serve(g, w, r)
	return w
}

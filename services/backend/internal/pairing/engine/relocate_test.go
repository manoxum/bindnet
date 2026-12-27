package engine

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/store"
)

// O IP de B mudou: A reencontra-o pelo fingerprint e so o aceita porque B
// prova a chave do emparelhamento.
func TestPeerRelocatedByFingerprint(t *testing.T) {
	a, _, id, _ := pairedNodes(t)
	ctx := context.Background()
	setChannels(t, a, id, "127.0.0.9:8531") // ninguem escuta aqui
	a.Reconciler.SetLocator(func(context.Context) ([]model.Found, error) {
		return []model.Found{
			{Address: "127.0.0.1:8531", Fingerprint: "cccccccccccccccccccccccccccccccc"},
			{Address: "127.0.0.1:8531", Fingerprint: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"},
		}, nil
	})
	a.Reconciler.SyncOnce(ctx)
	p, _ := store.Get(ctx, a.Node.DB, id)
	if p.State != model.StateActive || len(p.Channels) == 0 || p.Channels[0] != "127.0.0.1:8531" {
		t.Fatalf("estado %s, canais %v: devia estar ativo e reencontrado em 127.0.0.1:8531", p.State, p.Channels)
	}
}

// Um IP antigo que passou para outro servidor responde 404 a tudo: isso nao
// e o outro Bindnet a recusar, o emparelhamento nao se revoga.
func TestStaleChannelAnsweringNotFoundDoesNotRevoke(t *testing.T) {
	a, _, id, _ := pairedNodes(t)
	ctx := context.Background()
	listener, err := net.Listen("tcp", "127.0.0.3:"+a.Node.PanelPort)
	if err != nil {
		t.Skipf("sem 127.0.0.3: %v", err)
	}
	other := httptest.NewUnstartedServer(http.NotFoundHandler())
	other.Listener = listener
	other.Start()
	t.Cleanup(other.Close)
	setChannels(t, a, id, "127.0.0.3:8531")
	a.Reconciler.SyncOnce(ctx)
	p, _ := store.Get(ctx, a.Node.DB, id)
	if p.State != model.StateActive {
		t.Fatalf("estado %s: o 404 de outro servidor revogou o emparelhamento", p.State)
	}
}

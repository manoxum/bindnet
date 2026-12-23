package pairing

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"testing"
)

// Antes de aceitar vai so o minimo: um unico caminho de resposta, sem o
// gateway (pedido direto) nem os outros canais.
func TestRequestCarriesOnlyOneReturnPath(t *testing.T) {
	hostLookup = func(_ context.Context, to string) (HostInfo, error) {
		return HostInfo{Addresses: []string{"10.0.0.5", "192.168.1.9"}, Source: "10.0.0.5"}, nil
	}
	defer func() { hostLookup = nil }()
	s := &Service{}
	me := Identity{Fingerprint: strings.Repeat("a", 32), NodeName: "A", Gateway: "https://a.exemplo.com", CA: "ca", DiscoverPort: "8531", Visible: true}
	p := Pairing{ID: newID(), PublicKey: strings.Repeat("b", 64)}

	direct := s.requestFor(context.Background(), p, me, Terms{Consume: true}, "10.0.0.9:8531")
	if len(direct.Channels) != 1 || direct.Channels[0] != "10.0.0.5:8531" || direct.Gateway != "" {
		t.Fatalf("pedido direto leva %v e gateway %q; devia levar so 10.0.0.5:8531", direct.Channels, direct.Gateway)
	}
	viaGateway := s.requestFor(context.Background(), p, me, Terms{Consume: true}, "https://b.exemplo.com")
	if len(viaGateway.Channels) != 0 || viaGateway.Gateway != me.Gateway {
		t.Fatalf("pedido pelo gateway leva %v e gateway %q; devia levar so o gateway proprio", viaGateway.Channels, viaGateway.Gateway)
	}
}

func pairedNodes(t *testing.T) (a, b *Service, id string, serverB *httptest.Server) {
	dsnA, dsnB := os.Getenv("BINDNET_TEST_DATABASE_URL_A"), os.Getenv("BINDNET_TEST_DATABASE_URL_B")
	if dsnA == "" || dsnB == "" {
		t.Skip("BINDNET_TEST_DATABASE_URL_A/_B nao definidos")
	}
	isHostOwn = func(net.IP) bool { return false }
	t.Cleanup(func() { isHostOwn = hostOwnIP })
	var serverA *httptest.Server
	a, serverA = testNode(t, dsnA, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "flowcore.a.bnet.com")
	b, serverB = testNode(t, dsnB, "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "app.b.bnet.com")
	a.panelPort, b.panelPort = port(serverB), port(serverA)
	ctx := context.Background()
	issued, err := a.Issue(ctx, "127.0.0.1:8531", nil, Terms{OfferEnabled: true, OfferServices: []string{"flowcore.a.bnet.com"}, Consume: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Accept(ctx, issued.ID, Terms{OfferEnabled: true, OfferServices: []string{"app.b.bnet.com"}, Consume: true}); err != nil {
		t.Fatal(err)
	}
	return a, b, issued.ID, serverB
}

func setChannels(t *testing.T, s *Service, id string, channels ...string) {
	p, err := getPairing(context.Background(), s.db, id)
	if err != nil {
		t.Fatal(err)
	}
	p.Channels = channels
	if err := savePairing(context.Background(), s.db, p); err != nil {
		t.Fatal(err)
	}
}

// O IP de B mudou: A reencontra-o pelo fingerprint e so o aceita porque B
// prova a chave do emparelhamento.
func TestPeerRelocatedByFingerprint(t *testing.T) {
	a, _, id, _ := pairedNodes(t)
	ctx := context.Background()
	setChannels(t, a, id, "127.0.0.9:8531") // ninguem escuta aqui
	a.SetLocator(func(context.Context) ([]Found, error) {
		return []Found{
			{Address: "127.0.0.1:8531", Fingerprint: "cccccccccccccccccccccccccccccccc"},
			{Address: "127.0.0.1:8531", Fingerprint: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"},
		}, nil
	})
	a.syncOnce(ctx)
	p, _ := getPairing(ctx, a.db, id)
	if p.State != StateActive || len(p.Channels) == 0 || p.Channels[0] != "127.0.0.1:8531" {
		t.Fatalf("estado %s, canais %v: devia estar ativo e reencontrado em 127.0.0.1:8531", p.State, p.Channels)
	}
}

// Um IP antigo que passou para outro servidor responde 404 a tudo: isso nao
// e o outro Bindnet a recusar, o emparelhamento nao se revoga.
func TestStaleChannelAnsweringNotFoundDoesNotRevoke(t *testing.T) {
	a, _, id, _ := pairedNodes(t)
	ctx := context.Background()
	listener, err := net.Listen("tcp", "127.0.0.3:"+a.panelPort)
	if err != nil {
		t.Skipf("sem 127.0.0.3: %v", err)
	}
	other := httptest.NewUnstartedServer(http.NotFoundHandler())
	other.Listener = listener
	other.Start()
	t.Cleanup(other.Close)
	setChannels(t, a, id, "127.0.0.3:8531")
	a.syncOnce(ctx)
	p, _ := getPairing(ctx, a.db, id)
	if p.State != StateActive {
		t.Fatalf("estado %s: o 404 de outro servidor revogou o emparelhamento", p.State)
	}
}

// serveOn publica um handler num IP de loopback (porta do painel do outro).
func serveOn(t *testing.T, ip, port string, handler http.Handler) {
	listener, err := net.Listen("tcp", ip+":"+port)
	if err != nil {
		t.Skipf("sem %s: %v", ip, err)
	}
	server := httptest.NewUnstartedServer(handler)
	server.Listener = listener
	server.Start()
	t.Cleanup(server.Close)
}

// Reforco de canal: so entra um canal que chega mesmo ao Bindnet emparelhado
// (resposta assinada com a chave do emparelhamento) e sobrevive a sincronizacao.
func TestAddChannelChecksReachability(t *testing.T) {
	a, _, id, serverB := pairedNodes(t)
	ctx := context.Background()
	target, _ := url.Parse(serverB.URL)
	serveOn(t, "127.0.0.4", a.panelPort, httputil.NewSingleHostReverseProxy(target)) // chega a B
	serveOn(t, "127.0.0.6", a.panelPort, http.NotFoundHandler())                     // outro servidor

	if _, err := a.AddChannel(ctx, id, "127.0.0.5:8531"); err == nil {
		t.Fatal("canal sem ninguem a escutar foi aceite")
	}
	if _, err := a.AddChannel(ctx, id, "127.0.0.6:8531"); err == nil {
		t.Fatal("canal de outro servidor foi aceite")
	}
	if _, err := a.AddChannel(ctx, id, "127.0.0.1:8531"); err == nil {
		t.Fatal("canal ja guardado foi aceite outra vez")
	}
	p, err := a.AddChannel(ctx, id, "127.0.0.4:8531")
	if err != nil || len(p.ManualChannels) != 1 || p.ManualChannels[0] != "127.0.0.4:8531" {
		t.Fatalf("canal valido recusado: %v %v", p.ManualChannels, err)
	}
	a.syncOnce(ctx)
	p, _ = getPairing(ctx, a.db, id)
	if len(p.ManualChannels) != 1 || !containsChannel(orderedChannels(p), "127.0.0.4:8531") {
		t.Fatalf("a sincronizacao perdeu o canal acrescentado a mao: %v", p.ManualChannels)
	}
	if p, err = a.RemoveChannel(ctx, id, "127.0.0.4:8531"); err != nil || len(p.ManualChannels) != 0 {
		t.Fatalf("remover canal: %v %v", p.ManualChannels, err)
	}
}

// A lista de canais diz qual funciona: so o que chega ao Bindnet certo com a
// chave do emparelhamento conta.
func TestProbeChannelsMarksWorkingOne(t *testing.T) {
	a, _, id, _ := pairedNodes(t)
	setChannels(t, a, id, "127.0.0.9:8531", "127.0.0.1:8531")
	statuses, err := a.ProbeChannels(context.Background(), id)
	if err != nil || len(statuses) != 2 {
		t.Fatalf("%v %v", statuses, err)
	}
	for _, status := range statuses {
		if want := status.Channel == "127.0.0.1:8531"; status.Working != want || (!status.Working && status.Error == "") {
			t.Fatalf("canal %s: funcional=%v erro=%q", status.Channel, status.Working, status.Error)
		}
	}
}

package engine

import (
	"context"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/netaddr"
	"bindnet/backend/internal/pairing/signing"
	"bindnet/backend/internal/pairing/store"
)

// Dois Bindnets (bases e servidores proprios) emparelham, autorizam,
// sincronizam e revogam. BINDNET_TEST_DATABASE_URL_A e _B com as migracoes.
func TestPairingProtocolEndToEnd(t *testing.T) {
	dsnA, dsnB := os.Getenv("BINDNET_TEST_DATABASE_URL_A"), os.Getenv("BINDNET_TEST_DATABASE_URL_B")
	if dsnA == "" || dsnB == "" {
		t.Skip("BINDNET_TEST_DATABASE_URL_A/_B nao definidos")
	}
	netaddr.IsHostOwn = func(net.IP) bool { return false }
	defer func() { netaddr.IsHostOwn = netaddr.HostOwnIP }()
	ctx := context.Background()
	a, serverA := testNode(t, dsnA, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "flowcore.a.bnet.com")
	b, serverB := testNode(t, dsnB, "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "app.b.bnet.com")
	a.Node.PanelPort, b.Node.PanelPort = port(serverB), port(serverA)

	inHour, inHalf := time.Now().Add(time.Hour), time.Now().Add(30*time.Minute)
	if _, err := a.Actions.Issue(ctx, "127.0.0.1:8531", nil, model.Terms{OfferEnabled: true, OfferServices: []string{"nao.exposto.bnet.com"}, Consume: true}); err == nil {
		t.Fatal("oferecer um nome nao exposto devia falhar")
	}
	issued, err := a.Actions.Issue(ctx, "127.0.0.1:8531", nil, model.Terms{OfferEnabled: true, OfferServices: []string{"flowcore.a.bnet.com"}, Consume: true, ExpiresAt: &inHour})
	if err != nil {
		t.Fatal(err)
	}
	received, err := store.Get(ctx, b.Node.DB, issued.ID)
	if err != nil || received.State != model.StatePendingIn || !received.OfferEnabled || len(received.Channels) == 0 || received.Channels[0] != "127.0.0.1:8531" {
		t.Fatalf("pedido recebido = %+v, %v", received, err)
	}
	if _, err := b.Actions.Accept(ctx, issued.ID, model.Terms{OfferEnabled: true, OfferServices: []string{"app.b.bnet.com"}, Consume: true, ExpiresAt: &inHalf}); err != nil {
		t.Fatal(err)
	}
	pa, _ := store.Get(ctx, a.Node.DB, issued.ID)
	pb, _ := store.Get(ctx, b.Node.DB, issued.ID)
	if pa.State != model.StateActive || pb.State != model.StateActive || pa.SharedKey == "" || pa.SharedKey != pb.SharedKey {
		t.Fatalf("estados/chaves: A=%s B=%s", pa.State, pb.State)
	}
	if strings.Join(pa.PeerOfferServices, ",") != "app.b.bnet.com" || strings.Join(pb.PeerOfferServices, ",") != "flowcore.a.bnet.com" {
		t.Fatalf("ofertas: A recebe %v, B recebe %v", pa.PeerOfferServices, pb.PeerOfferServices)
	}
	if !pa.EffectiveExpiry().Equal(*pb.EffectiveExpiry()) {
		t.Fatalf("validade efetiva diferente: %v %v", pa.EffectiveExpiry(), pb.EffectiveExpiry())
	}
	if pa.Public(time.Now()).VerificationCode != pb.Public(time.Now()).VerificationCode {
		t.Fatal("codigo de verificacao diferente nos dois lados")
	}

	tokenB := signing.Token(pb.ID, pb.SharedKey) // o tunel de B usa este token para chegar a A
	if !authorizeAs(a, tokenB, "flowcore.a.bnet.com", "10.0.0.5") || !authorizeAs(a, tokenB, "x.flowcore.a.bnet.com", "10.0.0.5") {
		t.Fatal("token valido recusado")
	}
	if authorizeAs(a, tokenB, "outro.a.bnet.com", "10.0.0.5") || authorizeAs(a, pb.ID+".falso", "flowcore.a.bnet.com", "10.0.0.5") || authorizeAs(a, "", "flowcore.a.bnet.com", "10.0.0.5") {
		t.Fatal("pedido sem token valido ou para nome nao oferecido aceite")
	}
	if a.Reconciler.SyncOnce(ctx) {
		t.Fatal("sincronizar sem mudancas nao devia mudar nada")
	}

	if _, err := b.Actions.End(ctx, issued.ID); err != nil {
		t.Fatal(err)
	}
	pa, _ = store.Get(ctx, a.Node.DB, issued.ID)
	pb, _ = store.Get(ctx, b.Node.DB, issued.ID)
	if pa.State != model.StateRevokedRemote || pb.State != model.StateRevokedLocal {
		t.Fatalf("revogacao: A=%s B=%s", pa.State, pb.State)
	}
	if authorizeAs(a, tokenB, "flowcore.a.bnet.com", "10.0.0.5") {
		t.Fatal("token de emparelhamento revogado aceite")
	}

	// Recusa de um pedido novo.
	again, err := a.Actions.Issue(ctx, "127.0.0.1:8531", nil, model.Terms{Consume: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Actions.Accept(ctx, again.ID, model.Terms{OfferEnabled: true, OfferServices: []string{"app.b.bnet.com"}, Consume: true}); err == nil {
		t.Fatal("aceitar a usar servicos que o emissor nao oferece devia falhar")
	}
	if _, err := b.Actions.End(ctx, again.ID); err != nil {
		t.Fatal(err)
	}
	pa, _ = store.Get(ctx, a.Node.DB, again.ID)
	if pa.State != model.StateDeclinedRemote {
		t.Fatalf("recusa: A=%s", pa.State)
	}
}

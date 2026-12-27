package engine

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"bindnet/backend/internal/pairing/mobile"
	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/netaddr"
	"bindnet/backend/internal/pairing/protocol"
	"bindnet/backend/internal/pairing/signing"
	"bindnet/backend/internal/pairing/store"
)

// Um celular (sem canais nem servidor) pede, le a aceitacao, assina o status,
// usa o token e ve a revogacao. BINDNET_TEST_DATABASE_URL_A com as migracoes.
func TestMobilePairingEndToEnd(t *testing.T) {
	dsn := os.Getenv("BINDNET_TEST_DATABASE_URL_A")
	if dsn == "" {
		t.Skip("BINDNET_TEST_DATABASE_URL_A nao definido")
	}
	netaddr.IsHostOwn = func(net.IP) bool { return false }
	defer func() { netaddr.IsHostOwn = netaddr.HostOwnIP }()
	ctx := context.Background()
	s, _ := testNode(t, dsn, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "app.a.bnet.com")
	catalog := []model.ResolvedName{{Name: "app.a.bnet.com", Kind: model.NameExposed, TLS: true}, {Name: "loja.local.com", Kind: model.NameLocal, TLS: true}}
	s.Node.SetCatalog(func(context.Context) ([]model.ResolvedName, error) { return catalog, nil })
	mux := http.NewServeMux()
	s.RegisterPeerRoutes(mux)

	private, public, _ := signing.NewKeyPair()
	id := model.NewID()
	request := protocol.RequestMessage{ID: id, Fingerprint: "cccccccccccccccccccccccccccccccc", NodeName: "Pixel", DiscoverPort: "0", PublicKey: public,
		CA: testCA(t), Consume: true, Mobile: true, OfferEnabled: true, OfferServices: []string{"nao.serve.bnet.com"}, Channels: []string{"10.0.0.9:80"}}
	if _, status, err := s.Inbound.Request(ctx, "10.0.0.9", request); err != nil {
		t.Fatal(status, err)
	}
	p, err := store.Get(ctx, s.Node.DB, id)
	if err != nil || !p.Mobile || len(p.Channels) != 0 || p.PeerOfferEnabled || !p.OfferEnabled {
		t.Fatalf("pedido do celular = %+v, %v", p, err)
	}

	call := func(suffix, key string) (*httptest.ResponseRecorder, []byte) {
		path := "/api/mesh/pairing/" + id + suffix
		r := httptest.NewRequest("GET", path, nil)
		if key != "" {
			now := time.Now().Unix()
			r.Header.Set(signing.HeaderPairingID, id)
			r.Header.Set(signing.HeaderTimestamp, strconv.FormatInt(now, 10))
			r.Header.Set(signing.HeaderSignature, signing.Sign(key, "GET", path, now, nil))
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w, w.Body.Bytes()
	}
	readAccept := func() mobile.AcceptReply {
		w, body := call("/accept", "")
		var reply mobile.AcceptReply
		if w.Code != http.StatusOK || json.Unmarshal(body, &reply) != nil {
			t.Fatalf("accept = %d %s", w.Code, body)
		}
		return reply
	}
	if reply := readAccept(); reply.State != model.StatePendingIn || reply.Accept != nil {
		t.Fatalf("antes de aceitar = %+v", reply)
	}
	if _, err := s.Actions.Accept(ctx, id, model.Terms{OfferEnabled: true, OfferServices: []string{"app.a.bnet.com"}}); err != nil {
		t.Fatal(err)
	}
	reply := readAccept()
	if reply.State != model.StateActive || reply.Accept == nil || strings.Join(reply.Accept.OfferServices, ",") != "app.a.bnet.com" {
		t.Fatalf("depois de aceitar = %+v", reply)
	}
	shared, err := signing.DeriveSharedKey(private, reply.Accept.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	w, body := call("/status", shared)
	path := "/api/mesh/pairing/" + id + "/status"
	if err := signing.Verify(shared, signing.ResponseMethod, path, w.Header().Get(signing.HeaderTimestamp), w.Header().Get(signing.HeaderSignature), body, time.Now()); err != nil {
		t.Fatalf("status sem assinatura valida: %v (%s)", err, body)
	}
	if !authorizeAs(s, signing.Token(id, shared), "app.a.bnet.com", "10.0.0.9") || authorizeAs(s, signing.Token(id, shared), "outro.a.bnet.com", "10.0.0.9") {
		t.Fatal("autorizacao do token do celular errada")
	}
	checkPhoneCertificate(t, s, mux, id, shared)
	// Um nome local que nao esta exposto na malha tambem pode ser libertado; tudo
	// inclui o que o computador passar a resolver depois.
	if _, err := s.Actions.UpdateOffer(ctx, id, []string{"nao.existe.com"}, nil, false, nil); err == nil {
		t.Fatal("aceitou um nome que o computador nao resolve")
	}
	if _, err := s.Actions.UpdateOffer(ctx, id, []string{"loja.local.com"}, nil, false, nil); err != nil {
		t.Fatal(err)
	}
	if token := signing.Token(id, shared); !authorizeAs(s, token, "loja.local.com", "10.0.0.9") || authorizeAs(s, token, "novo.local.com", "10.0.0.9") {
		t.Fatal("oferta parcial errada")
	}
	if p, err := s.Actions.UpdateOffer(ctx, id, nil, nil, true, nil); err != nil || !p.OfferEnabled || !p.OfferAll {
		t.Fatalf("libertar tudo = %+v, %v", p, err)
	}
	catalog = append(catalog, model.ResolvedName{Name: "novo.local.com", Kind: model.NameLocal, Subdomains: true})
	s.Node.Auth.Clear()
	if token := signing.Token(id, shared); !authorizeAs(s, token, "a.novo.local.com", "10.0.0.9") || authorizeAs(s, token, "x.loja.local.com", "10.0.0.9") {
		t.Fatal("tudo devia seguir o que o computador resolve")
	}
	if _, body := call("/status", shared); !strings.Contains(string(body), `"loja.local.com","novo.local.com"`) {
		t.Fatalf("status sem os nomes todos: %s", body)
	}
	if s.Reconciler.SyncOnce(ctx) {
		t.Fatal("o ciclo nao devia tentar sincronizar um celular")
	}
	// A validade dos servicos acaba so com eles: o emparelhamento continua.
	soon := time.Now().Add(300 * time.Millisecond)
	if _, err := s.Actions.UpdateOffer(ctx, id, []string{"loja.local.com"}, nil, false, &soon); err != nil {
		t.Fatal(err)
	}
	time.Sleep(400 * time.Millisecond)
	if p, err := store.Get(ctx, s.Node.DB, id); err != nil || p.OfferEnabled || p.State != model.StateActive || p.Offers("loja.local.com") {
		t.Fatalf("a oferta devia ter acabado: %+v %v", p, err)
	}
	ended, err := s.Actions.End(ctx, id)
	if err != nil || ended.State != model.StateRevokedLocal || ended.LastError != "" {
		t.Fatalf("revogar = %+v, %v", ended, err)
	}
	if _, body := call("/status", shared); !strings.Contains(string(body), model.StateRevokedLocal) {
		t.Fatalf("o celular devia ver a revogacao: %s", body)
	}
}

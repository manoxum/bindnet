package pairing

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
)

// Um celular (sem canais nem servidor) pede, le a aceitacao, assina o status,
// usa o token e ve a revogacao. BINDNET_TEST_DATABASE_URL_A com as migracoes.
func TestMobilePairingEndToEnd(t *testing.T) {
	dsn := os.Getenv("BINDNET_TEST_DATABASE_URL_A")
	if dsn == "" {
		t.Skip("BINDNET_TEST_DATABASE_URL_A nao definido")
	}
	isHostOwn = func(net.IP) bool { return false }
	defer func() { isHostOwn = hostOwnIP }()
	ctx := context.Background()
	s, _ := testNode(t, dsn, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "app.a.bnet.com")
	catalog := []ResolvedName{{Name: "app.a.bnet.com", Kind: NameExposed, TLS: true}, {Name: "loja.local.com", Kind: NameLocal, TLS: true}}
	s.SetCatalog(func(context.Context) ([]ResolvedName, error) { return catalog, nil })
	mux := http.NewServeMux()
	registerPeerRoutes(mux, s)

	private, public, _ := newKeyPair()
	id := newID()
	request := requestMessage{ID: id, Fingerprint: "cccccccccccccccccccccccccccccccc", NodeName: "Pixel", DiscoverPort: "0", PublicKey: public,
		CA: testCA(t), Consume: true, Mobile: true, OfferEnabled: true, OfferServices: []string{"nao.serve.bnet.com"}, Channels: []string{"10.0.0.9:80"}}
	if _, status, err := s.receiveRequest(ctx, "10.0.0.9", request); err != nil {
		t.Fatal(status, err)
	}
	p, err := getPairing(ctx, s.db, id)
	if err != nil || !p.Mobile || len(p.Channels) != 0 || p.PeerOfferEnabled || !p.OfferEnabled {
		t.Fatalf("pedido do celular = %+v, %v", p, err)
	}

	call := func(suffix, key string) (*httptest.ResponseRecorder, []byte) {
		path := "/api/mesh/pairing/" + id + suffix
		r := httptest.NewRequest("GET", path, nil)
		if key != "" {
			now := time.Now().Unix()
			r.Header.Set(HeaderPairingID, id)
			r.Header.Set(HeaderTimestamp, strconv.FormatInt(now, 10))
			r.Header.Set(HeaderSignature, Sign(key, "GET", path, now, nil))
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w, w.Body.Bytes()
	}
	readAccept := func() mobileAcceptReply {
		w, body := call("/accept", "")
		var reply mobileAcceptReply
		if w.Code != http.StatusOK || json.Unmarshal(body, &reply) != nil {
			t.Fatalf("accept = %d %s", w.Code, body)
		}
		return reply
	}
	if reply := readAccept(); reply.State != StatePendingIn || reply.Accept != nil {
		t.Fatalf("antes de aceitar = %+v", reply)
	}
	if _, err := s.Accept(ctx, id, Terms{OfferEnabled: true, OfferServices: []string{"app.a.bnet.com"}}); err != nil {
		t.Fatal(err)
	}
	reply := readAccept()
	if reply.State != StateActive || reply.Accept == nil || strings.Join(reply.Accept.OfferServices, ",") != "app.a.bnet.com" {
		t.Fatalf("depois de aceitar = %+v", reply)
	}
	shared, err := deriveSharedKey(private, reply.Accept.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	w, body := call("/status", shared)
	path := "/api/mesh/pairing/" + id + "/status"
	if err := Verify(shared, responseMethod, path, w.Header().Get(HeaderTimestamp), w.Header().Get(HeaderSignature), body, time.Now()); err != nil {
		t.Fatalf("status sem assinatura valida: %v (%s)", err, body)
	}
	if !authorizeAs(s, Token(id, shared), "app.a.bnet.com", "10.0.0.9") || authorizeAs(s, Token(id, shared), "outro.a.bnet.com", "10.0.0.9") {
		t.Fatal("autorizacao do token do celular errada")
	}
	s.SetLeafSigner(func(key []byte, name string) (string, error) { return string(key) + ":" + name, nil })
	issue := func(name string) (int, string) {
		path, body := "/api/mesh/pairing/"+id+"/certificate", []byte(`{"name":"`+name+`","publicKey":"Y2hhdmU="}`)
		r := httptest.NewRequest("POST", path, strings.NewReader(string(body)))
		now := time.Now().Unix()
		r.Header.Set(HeaderPairingID, id)
		r.Header.Set(HeaderTimestamp, strconv.FormatInt(now, 10))
		r.Header.Set(HeaderSignature, Sign(shared, "POST", path, now, body))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	if code, body := issue("app.a.bnet.com"); code != http.StatusOK || !strings.Contains(body, "chave:app.a.bnet.com") {
		t.Fatalf("certificado = %d %s", code, body)
	}
	if code, _ := issue("banco.com"); code != http.StatusForbidden {
		t.Fatalf("emitiu para um nome nao libertado: %d", code)
	}
	// Um nome local que nao esta exposto na malha tambem pode ser libertado; tudo
	// inclui o que o computador passar a resolver depois.
	if _, err := s.UpdateOffer(ctx, id, []string{"nao.existe.com"}, nil, false, nil); err == nil {
		t.Fatal("aceitou um nome que o computador nao resolve")
	}
	if _, err := s.UpdateOffer(ctx, id, []string{"loja.local.com"}, nil, false, nil); err != nil {
		t.Fatal(err)
	}
	if token := Token(id, shared); !authorizeAs(s, token, "loja.local.com", "10.0.0.9") || authorizeAs(s, token, "novo.local.com", "10.0.0.9") {
		t.Fatal("oferta parcial errada")
	}
	if p, err := s.UpdateOffer(ctx, id, nil, nil, true, nil); err != nil || !p.OfferEnabled || !p.OfferAll {
		t.Fatalf("libertar tudo = %+v, %v", p, err)
	}
	catalog = append(catalog, ResolvedName{Name: "novo.local.com", Kind: NameLocal, Subdomains: true})
	s.auth.clear()
	if token := Token(id, shared); !authorizeAs(s, token, "a.novo.local.com", "10.0.0.9") || authorizeAs(s, token, "x.loja.local.com", "10.0.0.9") {
		t.Fatal("tudo devia seguir o que o computador resolve")
	}
	if _, body := call("/status", shared); !strings.Contains(string(body), `"loja.local.com","novo.local.com"`) {
		t.Fatalf("status sem os nomes todos: %s", body)
	}
	if s.syncOnce(ctx) {
		t.Fatal("o ciclo nao devia tentar sincronizar um celular")
	}
	// A validade dos servicos acaba so com eles: o emparelhamento continua.
	soon := time.Now().Add(300 * time.Millisecond)
	if _, err := s.UpdateOffer(ctx, id, []string{"loja.local.com"}, nil, false, &soon); err != nil {
		t.Fatal(err)
	}
	time.Sleep(400 * time.Millisecond)
	if p, err := getPairing(ctx, s.db, id); err != nil || p.OfferEnabled || p.State != StateActive || p.Offers("loja.local.com") {
		t.Fatalf("a oferta devia ter acabado: %+v %v", p, err)
	}
	ended, err := s.End(ctx, id)
	if err != nil || ended.State != StateRevokedLocal || ended.LastError != "" {
		t.Fatalf("revogar = %+v, %v", ended, err)
	}
	if _, body := call("/status", shared); !strings.Contains(string(body), StateRevokedLocal) {
		t.Fatalf("o celular devia ver a revogacao: %s", body)
	}
}

// Um emparelhamento normal nunca expoe a aceitacao guardada.
func TestMobileAcceptOnlyForMobile(t *testing.T) {
	dsn := os.Getenv("BINDNET_TEST_DATABASE_URL_A")
	if dsn == "" {
		t.Skip("BINDNET_TEST_DATABASE_URL_A nao definido")
	}
	s, _ := testNode(t, dsn, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "app.a.bnet.com")
	id := newID()
	if err := savePairing(context.Background(), s.db, Pairing{ID: id, Role: RoleReceiver, State: StateActive, PeerFingerprint: "dddddddddddddddddddddddddddddddd"}); err != nil {
		t.Fatal(err)
	}
	if _, status := s.mobileAccept(context.Background(), id); status != http.StatusNotFound {
		t.Fatalf("status = %d", status)
	}
}

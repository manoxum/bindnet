package engine

import (
	"bytes"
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
	"bindnet/backend/internal/pairing/protocol"
	"bindnet/backend/internal/pairing/respond"
	"bindnet/backend/internal/pairing/signing"
	"bindnet/backend/internal/pairing/store"
)

// O dono escolhe os servicos e pede; o celular aceita com a assinatura da
// chave partilhada. BINDNET_TEST_DATABASE_URL_A com as migracoes.
func TestComputerRequestsPhone(t *testing.T) {
	dsn := os.Getenv("BINDNET_TEST_DATABASE_URL_A")
	if dsn == "" {
		t.Skip("BINDNET_TEST_DATABASE_URL_A nao definido")
	}
	address := privateIPv4(t)
	ctx := context.Background()
	s, _ := testNode(t, dsn, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "app.a.bnet.com")
	s.Node.SetCatalog(func(context.Context) ([]model.ResolvedName, error) {
		return []model.ResolvedName{{Name: "app.a.bnet.com", Kind: model.NameExposed}, {Name: "loja.local.com", Kind: model.NameLocal}}, nil
	})
	mux := http.NewServeMux()
	s.RegisterPeerRoutes(mux)

	const phoneID = "cccccccccccccccccccccccccccccccc"
	var received protocol.RequestMessage
	listener, err := net.Listen("tcp4", net.JoinHostPort(address, "0"))
	if err != nil {
		t.Skip(err)
	}
	phone := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/_bindnet/pairing/inbox" || json.NewDecoder(r.Body).Decode(&received) != nil {
			http.NotFound(w, r)
			return
		}
		respond.JSON(w, http.StatusOK, protocol.IdentityMessage{Fingerprint: phoneID, NodeName: "Pixel"})
	}))
	phone.Listener.Close()
	phone.Listener = listener
	phone.Start()
	defer phone.Close()
	_, mobile.DialPort, _ = net.SplitHostPort(listener.Addr().String())
	defer func() { mobile.DialPort = mobile.PhonePort }()

	target := net.JoinHostPort(address, mobile.DialPort)
	if _, err := s.Phones.IssueToPhone(ctx, target, "dddddddddddddddddddddddddddddddd", model.Terms{OfferAll: true}); err == nil {
		t.Fatal("aceitou outro celular no mesmo endereco")
	}
	p, err := s.Phones.IssueToPhone(ctx, target, phoneID, model.Terms{OfferAll: true})
	if err != nil || p.State != model.StatePendingOut || !p.Mobile || received.ID != p.ID || len(received.OfferServices) != 2 {
		t.Fatalf("pedido = %+v, %+v, %v", p, received, err)
	}
	if s.Reconciler.SyncOnce(ctx) {
		t.Fatal("o ciclo nao devia consultar um celular pendente")
	}

	private, public, _ := signing.NewKeyPair()
	shared, err := signing.DeriveSharedKey(private, received.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	accept := func(key string) int {
		body, _ := json.Marshal(protocol.AcceptMessage{Fingerprint: phoneID, NodeName: "Pixel", PublicKey: public, CA: testCA(t), Consume: true, Channels: []string{"10.0.0.9:80"}})
		return signedPost(mux, "/api/mesh/pairing/"+p.ID+"/accept", p.ID, key, body)
	}
	if code := accept("00" + shared[2:]); code != http.StatusUnauthorized {
		t.Fatalf("assinatura errada = %d", code)
	}
	if code := accept(shared); code != http.StatusNoContent {
		t.Fatalf("aceitar = %d", code)
	}
	active, err := store.Get(ctx, s.Node.DB, p.ID)
	if err != nil || active.State != model.StateActive || !active.OfferAll || !active.OfferEnabled || active.PeerOfferEnabled || len(active.Channels) != 0 {
		t.Fatalf("ativo = %+v, %v", active, err)
	}
	if !authorizeAs(s, signing.Token(p.ID, shared), "loja.local.com", "10.0.0.9") {
		t.Fatal("o celular devia usar os servicos libertados")
	}
	if _, err := s.Phones.IssueToPhone(ctx, target, phoneID, model.Terms{OfferAll: true}); err == nil {
		t.Fatal("pediu a um celular ja emparelhado")
	}
	if code := accept(shared); code != http.StatusConflict {
		t.Fatalf("repetir a aceitacao = %d", code)
	}
}

func signedPost(mux http.Handler, path, id, key string, body []byte) int {
	r := httptest.NewRequest("POST", path, bytes.NewReader(body))
	now := time.Now().Unix()
	r.Header.Set(signing.HeaderPairingID, id)
	r.Header.Set(signing.HeaderTimestamp, strconv.FormatInt(now, 10))
	r.Header.Set(signing.HeaderSignature, signing.Sign(key, "POST", path, now, body))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w.Code
}

// privateIPv4 e um endereco de rede deste computador (o pedido so vai a esses).
func privateIPv4(t *testing.T) string {
	addresses, _ := net.InterfaceAddrs()
	for _, address := range addresses {
		if network, ok := address.(*net.IPNet); ok && network.IP.To4() != nil && network.IP.IsPrivate() {
			return network.IP.String()
		}
	}
	t.Skip("sem endereco de rede privado")
	return ""
}

// checkPhoneCertificate: so se emitem certificados para nomes libertados.
func checkPhoneCertificate(t *testing.T, s *Engine, mux *http.ServeMux, id, shared string) {
	s.Phones.SetLeafSigner(func(key []byte, name string) (string, error) { return string(key) + ":" + name, nil })
	issue := func(name string) (int, string) {
		path, body := "/api/mesh/pairing/"+id+"/certificate", []byte(`{"name":"`+name+`","publicKey":"Y2hhdmU="}`)
		r := httptest.NewRequest("POST", path, strings.NewReader(string(body)))
		now := time.Now().Unix()
		r.Header.Set(signing.HeaderPairingID, id)
		r.Header.Set(signing.HeaderTimestamp, strconv.FormatInt(now, 10))
		r.Header.Set(signing.HeaderSignature, signing.Sign(shared, "POST", path, now, body))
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
}

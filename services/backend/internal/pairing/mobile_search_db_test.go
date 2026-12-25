package pairing

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"
)

func TestSearchPhonesKeepsOnePerPhone(t *testing.T) {
	s := &Service{}
	if _, err := s.SearchPhones(context.Background()); err == nil {
		t.Fatal("sem worker devia falhar")
	}
	phone := "cccccccccccccccccccccccccccccccc"
	s.SetPhoneLocator(func(context.Context) ([]Found, error) {
		return []Found{{Address: "192.168.1.5:8532", Fingerprint: phone, NodeName: " Pixel "}, {Address: "10.0.0.5:8532", Fingerprint: phone}, {Address: "10.0.0.6:8532", Fingerprint: "x"}}, nil
	})
	found, err := s.SearchPhones(context.Background())
	if err != nil || len(found) != 1 || found[0].NodeName != "Pixel" || found[0].Address != "192.168.1.5:8532" {
		t.Fatalf("celulares = %+v, %v", found, err)
	}
}

func TestIssueToPhoneOnlyInLocalNetwork(t *testing.T) {
	for _, address := range []string{"", "8.8.8.8:8532", "backend:80", "127.0.0.1:8532", "192.168.1.5"} {
		if _, err := (&Service{}).IssueToPhone(context.Background(), address, "", Terms{OfferAll: true}); err == nil {
			t.Fatalf("aceitou %q", address)
		}
	}
}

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
	s.SetCatalog(func(context.Context) ([]ResolvedName, error) {
		return []ResolvedName{{Name: "app.a.bnet.com", Kind: NameExposed}, {Name: "loja.local.com", Kind: NameLocal}}, nil
	})
	mux := http.NewServeMux()
	registerPeerRoutes(mux, s)

	const phoneID = "cccccccccccccccccccccccccccccccc"
	var received requestMessage
	listener, err := net.Listen("tcp4", net.JoinHostPort(address, "0"))
	if err != nil {
		t.Skip(err)
	}
	phone := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/_bindnet/pairing/inbox" || json.NewDecoder(r.Body).Decode(&received) != nil {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, http.StatusOK, identityMessage{Fingerprint: phoneID, NodeName: "Pixel"})
	}))
	phone.Listener.Close()
	phone.Listener = listener
	phone.Start()
	defer phone.Close()
	_, phonePort, _ = net.SplitHostPort(listener.Addr().String())
	defer func() { phonePort = PhonePort }()

	target := net.JoinHostPort(address, phonePort)
	if _, err := s.IssueToPhone(ctx, target, "dddddddddddddddddddddddddddddddd", Terms{OfferAll: true}); err == nil {
		t.Fatal("aceitou outro celular no mesmo endereco")
	}
	p, err := s.IssueToPhone(ctx, target, phoneID, Terms{OfferAll: true})
	if err != nil || p.State != StatePendingOut || !p.Mobile || received.ID != p.ID || len(received.OfferServices) != 2 {
		t.Fatalf("pedido = %+v, %+v, %v", p, received, err)
	}
	if s.syncOnce(ctx) {
		t.Fatal("o ciclo nao devia consultar um celular pendente")
	}

	private, public, _ := newKeyPair()
	shared, err := deriveSharedKey(private, received.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	accept := func(key string) int {
		body, _ := json.Marshal(acceptMessage{Fingerprint: phoneID, NodeName: "Pixel", PublicKey: public, CA: testCA(t), Consume: true, Channels: []string{"10.0.0.9:80"}})
		return signedPost(mux, "/api/mesh/pairing/"+p.ID+"/accept", p.ID, key, body)
	}
	if code := accept("00" + shared[2:]); code != http.StatusUnauthorized {
		t.Fatalf("assinatura errada = %d", code)
	}
	if code := accept(shared); code != http.StatusNoContent {
		t.Fatalf("aceitar = %d", code)
	}
	active, err := getPairing(ctx, s.db, p.ID)
	if err != nil || active.State != StateActive || !active.OfferAll || !active.OfferEnabled || active.PeerOfferEnabled || len(active.Channels) != 0 {
		t.Fatalf("ativo = %+v, %v", active, err)
	}
	if !authorizeAs(s, Token(p.ID, shared), "loja.local.com", "10.0.0.9") {
		t.Fatal("o celular devia usar os servicos libertados")
	}
	if _, err := s.IssueToPhone(ctx, target, phoneID, Terms{OfferAll: true}); err == nil {
		t.Fatal("pediu a um celular ja emparelhado")
	}
	if code := accept(shared); code != http.StatusConflict {
		t.Fatalf("repetir a aceitacao = %d", code)
	}
}

func signedPost(mux http.Handler, path, id, key string, body []byte) int {
	r := httptest.NewRequest("POST", path, bytes.NewReader(body))
	now := time.Now().Unix()
	r.Header.Set(HeaderPairingID, id)
	r.Header.Set(HeaderTimestamp, strconv.FormatInt(now, 10))
	r.Header.Set(HeaderSignature, Sign(key, "POST", path, now, body))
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

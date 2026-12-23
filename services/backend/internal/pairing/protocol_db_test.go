package pairing

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/pem"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func testCA(t *testing.T) string {
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	template := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "teste"}, NotBefore: time.Now(), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

func testNode(t *testing.T, dsn, fingerprint, exposed string) (*Service, *httptest.Server) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	for _, statement := range []string{`DELETE FROM mesh_pairings`, `DELETE FROM mesh_exposures`, `DELETE FROM discover_node_identity`} {
		if _, err := db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO discover_node_identity (id, fingerprint) VALUES (1, $1)`, fingerprint); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO mesh_exposures (fqdn, service) VALUES ($1, 'svc.local.com')`, exposed); err != nil {
		t.Fatal(err)
	}
	s := NewService(db, testCA(t), nil)
	mux := http.NewServeMux()
	registerPeerRoutes(mux, s)
	// O canal direto fala com o nginx do outro no (/_bindnet/pairing).
	server := httptest.NewServer(http.StripPrefix("/_bindnet/pairing", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.URL.Path = "/api/mesh/pairing" + r.URL.Path
		mux.ServeHTTP(w, r)
	})))
	t.Cleanup(server.Close)
	return s, server
}

func port(server *httptest.Server) string {
	_, p, _ := net.SplitHostPort(strings.TrimPrefix(server.URL, "http://"))
	return p
}

func authorizeAs(s *Service, token, host, ip string) bool {
	r := httptest.NewRequest("GET", "/api/mesh/pairing/authorize", nil)
	r.Header.Set(HeaderToken, token)
	r.Header.Set(headerOriginalHost, host)
	r.Header.Set(headerOriginalIP, ip)
	return s.authorize(context.Background(), r)
}

// Dois Bindnets (bases e servidores proprios) emparelham, autorizam,
// sincronizam e revogam. BINDNET_TEST_DATABASE_URL_A e _B com as migracoes.
func TestPairingProtocolEndToEnd(t *testing.T) {
	dsnA, dsnB := os.Getenv("BINDNET_TEST_DATABASE_URL_A"), os.Getenv("BINDNET_TEST_DATABASE_URL_B")
	if dsnA == "" || dsnB == "" {
		t.Skip("BINDNET_TEST_DATABASE_URL_A/_B nao definidos")
	}
	isHostOwn = func(net.IP) bool { return false }
	defer func() { isHostOwn = hostOwnIP }()
	ctx := context.Background()
	a, serverA := testNode(t, dsnA, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "flowcore.a.bnet.com")
	b, serverB := testNode(t, dsnB, "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "app.b.bnet.com")
	a.panelPort, b.panelPort = port(serverB), port(serverA)

	inHour, inHalf := time.Now().Add(time.Hour), time.Now().Add(30*time.Minute)
	if _, err := a.Issue(ctx, "127.0.0.1:8531", nil, Terms{OfferEnabled: true, OfferServices: []string{"nao.exposto.bnet.com"}, Consume: true}); err == nil {
		t.Fatal("oferecer um nome nao exposto devia falhar")
	}
	issued, err := a.Issue(ctx, "127.0.0.1:8531", nil, Terms{OfferEnabled: true, OfferServices: []string{"flowcore.a.bnet.com"}, Consume: true, ExpiresAt: &inHour})
	if err != nil {
		t.Fatal(err)
	}
	received, err := getPairing(ctx, b.db, issued.ID)
	if err != nil || received.State != StatePendingIn || !received.OfferEnabled || len(received.Channels) == 0 || received.Channels[0] != "127.0.0.1:8531" {
		t.Fatalf("pedido recebido = %+v, %v", received, err)
	}
	if _, err := b.Accept(ctx, issued.ID, Terms{OfferEnabled: true, OfferServices: []string{"app.b.bnet.com"}, Consume: true, ExpiresAt: &inHalf}); err != nil {
		t.Fatal(err)
	}
	pa, _ := getPairing(ctx, a.db, issued.ID)
	pb, _ := getPairing(ctx, b.db, issued.ID)
	if pa.State != StateActive || pb.State != StateActive || pa.SharedKey == "" || pa.SharedKey != pb.SharedKey {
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

	tokenB := Token(pb.ID, pb.SharedKey) // o tunel de B usa este token para chegar a A
	if !authorizeAs(a, tokenB, "flowcore.a.bnet.com", "10.0.0.5") || !authorizeAs(a, tokenB, "x.flowcore.a.bnet.com", "10.0.0.5") {
		t.Fatal("token valido recusado")
	}
	if authorizeAs(a, tokenB, "outro.a.bnet.com", "10.0.0.5") || authorizeAs(a, pb.ID+".falso", "flowcore.a.bnet.com", "10.0.0.5") || authorizeAs(a, "", "flowcore.a.bnet.com", "10.0.0.5") {
		t.Fatal("pedido sem token valido ou para nome nao oferecido aceite")
	}
	if a.syncOnce(ctx) {
		t.Fatal("sincronizar sem mudancas nao devia mudar nada")
	}

	if _, err := b.End(ctx, issued.ID); err != nil {
		t.Fatal(err)
	}
	pa, _ = getPairing(ctx, a.db, issued.ID)
	pb, _ = getPairing(ctx, b.db, issued.ID)
	if pa.State != StateRevokedRemote || pb.State != StateRevokedLocal {
		t.Fatalf("revogacao: A=%s B=%s", pa.State, pb.State)
	}
	if authorizeAs(a, tokenB, "flowcore.a.bnet.com", "10.0.0.5") {
		t.Fatal("token de emparelhamento revogado aceite")
	}

	// Recusa de um pedido novo.
	again, err := a.Issue(ctx, "127.0.0.1:8531", nil, Terms{Consume: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Accept(ctx, again.ID, Terms{OfferEnabled: true, OfferServices: []string{"app.b.bnet.com"}, Consume: true}); err == nil {
		t.Fatal("aceitar a usar servicos que o emissor nao oferece devia falhar")
	}
	if _, err := b.End(ctx, again.ID); err != nil {
		t.Fatal(err)
	}
	pa, _ = getPairing(ctx, a.db, again.ID)
	if pa.State != StateDeclinedRemote {
		t.Fatalf("recusa: A=%s", pa.State)
	}
}

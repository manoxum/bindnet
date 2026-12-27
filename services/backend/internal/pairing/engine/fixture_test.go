package engine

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

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/netaddr"
	"bindnet/backend/internal/pairing/signing"
	"bindnet/backend/internal/pairing/store"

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

func testNode(t *testing.T, dsn, fingerprint, exposed string) (*Engine, *httptest.Server) {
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
	s := New(db, testCA(t), nil)
	mux := http.NewServeMux()
	s.RegisterPeerRoutes(mux)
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

func authorizeAs(s *Engine, token, host, ip string) bool {
	r := httptest.NewRequest("GET", "/api/mesh/pairing/authorize", nil)
	r.Header.Set(signing.HeaderToken, token)
	r.Header.Set("X-Original-Host", host)
	r.Header.Set("X-Original-IP", ip)
	return s.Gate.Authorize(context.Background(), r)
}

func pairedNodes(t *testing.T) (a, b *Engine, id string, serverB *httptest.Server) {
	dsnA, dsnB := os.Getenv("BINDNET_TEST_DATABASE_URL_A"), os.Getenv("BINDNET_TEST_DATABASE_URL_B")
	if dsnA == "" || dsnB == "" {
		t.Skip("BINDNET_TEST_DATABASE_URL_A/_B nao definidos")
	}
	netaddr.IsHostOwn = func(net.IP) bool { return false }
	t.Cleanup(func() { netaddr.IsHostOwn = netaddr.HostOwnIP })
	var serverA *httptest.Server
	a, serverA = testNode(t, dsnA, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "flowcore.a.bnet.com")
	b, serverB = testNode(t, dsnB, "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "app.b.bnet.com")
	a.Node.PanelPort, b.Node.PanelPort = port(serverB), port(serverA)
	ctx := context.Background()
	issued, err := a.Actions.Issue(ctx, "127.0.0.1:8531", nil, model.Terms{OfferEnabled: true, OfferServices: []string{"flowcore.a.bnet.com"}, Consume: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Actions.Accept(ctx, issued.ID, model.Terms{OfferEnabled: true, OfferServices: []string{"app.b.bnet.com"}, Consume: true}); err != nil {
		t.Fatal(err)
	}
	return a, b, issued.ID, serverB
}

func setChannels(t *testing.T, s *Engine, id string, channels ...string) {
	p, err := store.Get(context.Background(), s.Node.DB, id)
	if err != nil {
		t.Fatal(err)
	}
	p.Channels = channels
	if err := store.Save(context.Background(), s.Node.DB, p); err != nil {
		t.Fatal(err)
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

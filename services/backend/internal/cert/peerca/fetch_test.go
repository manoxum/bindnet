package peerca

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func testCertificatePEM(t *testing.T, isCA bool) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "remota"},
		NotBefore: time.Now(), NotAfter: time.Now().Add(time.Hour), IsCA: isCA, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

func serveFixed(t *testing.T, body string) (string, int) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/mesh/ca" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	host, rawPort, _ := net.SplitHostPort(server.Listener.Addr().String())
	port, _ := strconv.Atoi(rawPort)
	return host, port
}

func TestFetchRemoteCAAcceptsOnlyCACertificates(t *testing.T) {
	host, port := serveFixed(t, testCertificatePEM(t, true))
	if _, err := fetchRemoteCA(context.Background(), host, port); err != nil {
		t.Fatalf("CA valida recusada: %v", err)
	}
	host, port = serveFixed(t, testCertificatePEM(t, false))
	if _, err := fetchRemoteCA(context.Background(), host, port); err == nil {
		t.Fatal("certificado que nao e CA aceite")
	}
	host, port = serveFixed(t, "<html>painel</html>")
	if _, err := fetchRemoteCA(context.Background(), host, port); err == nil {
		t.Fatal("resposta que nao e PEM aceite")
	}
}

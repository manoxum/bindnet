package providers

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"io"
	"math/big"
	"net/http"
	"strings"
	"testing"
	"time"
)

func leapFixture(t *testing.T, now time.Time) (string, string, string) {
	t.Helper()
	caPublic, caKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test CA"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(48 * time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, caPublic, caKey)
	if err != nil {
		t.Fatal(err)
	}
	public, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "test client"}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(24 * time.Hour), ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
	leafDER, err := x509.CreateCertificate(rand.Reader, leaf, ca, public, caKey)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER})), string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: leafDER})), string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}))
}

const leapTestOptions = `{"auth":"SHA512","cipher":"AES-256-GCM","data-ciphers":"AES-256-GCM","tls-cipher":"TLS-ECDHE-ECDSA-WITH-AES-256-GCM-SHA384","tls-version-min":"1.2","nobind":true}`

func TestLEAPMaterialRequiresValidMatchingUnexpiredCredentials(t *testing.T) {
	now := time.Now()
	ca, cert, key := leapFixture(t, now)
	for _, test := range []struct{ ca, bundle string }{{ca, key + cert}, {"", key + cert + ca}, {"", "<key>\n" + key + "</key>\n<cert>\n" + cert + "</cert>\n<ca>\n" + ca + "</ca>\n"}} {
		material, err := parseLEAPMaterial(test.ca, test.bundle, now)
		if err != nil || material.ca != ca || material.certificate != cert || material.key != key || material.expiresAt.IsZero() {
			t.Fatalf("valid material failed: %v", err)
		}
	}
	_, _, otherKey := leapFixture(t, now)
	for _, test := range []struct {
		ca, bundle string
		now        time.Time
	}{{ca, cert + otherKey, now}, {ca, cert, now}, {"", key + cert, now}, {ca, key + cert + ca, now}, {ca, key + cert, now.Add(25 * time.Hour)}, {ca, key + cert, now.Add(-2 * time.Hour)}, {ca, key + cert + "garbage", now}} {
		if _, err := parseLEAPMaterial(test.ca, test.bundle, test.now); err == nil {
			t.Fatal("invalid material accepted")
		}
	}
}
func TestLEAPProfilePreservesTLSSettingsWithoutPasswordAuthentication(t *testing.T) {
	now := time.Now()
	ca, cert, key := leapFixture(t, now)
	material, err := parseLEAPMaterial(ca, key+cert, now)
	if err != nil {
		t.Fatal(err)
	}
	var configuration map[string]json.RawMessage
	if err := json.Unmarshal([]byte(leapTestOptions), &configuration); err != nil {
		t.Fatal(err)
	}
	options, err := leapOptions(configuration)
	if err != nil {
		t.Fatal(err)
	}
	server, err := leapProfile("riseup", leapEndpoint{"8.8.8.8", "FR", "udp", "1194"}, material, options)
	if err != nil || !server.CertificateOnly || server.Provider != "riseup" || server.Country != "FR" || server.ExpiresAt.IsZero() {
		t.Fatalf("invalid profile: %v", err)
	}
	for _, required := range []string{"remote-cert-tls server", "tls-version-min 1.2", "tls-cipher TLS-ECDHE-ECDSA-WITH-AES-256-GCM-SHA384", "script-security 0", "data-ciphers-fallback AES-256-GCM"} {
		if !strings.Contains(server.Profile, required) {
			t.Errorf("missing %s", required)
		}
	}
	if strings.Contains(server.Profile, "auth-user-pass") {
		t.Fatal("certificate-only profile asks for password")
	}
	for _, extra := range []string{`"up":"/evil"`, `"remote":"127.0.0.1 443"`} {
		var bad map[string]json.RawMessage
		_ = json.Unmarshal([]byte(strings.TrimSuffix(leapTestOptions, "}")+","+extra+"}"), &bad)
		if _, err := leapOptions(bad); err == nil {
			t.Fatal("untrusted directive accepted")
		}
	}
}

type leapTransport func(*http.Request) (*http.Response, error)

func (f leapTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestLEAPDiscoveryFetchesOneCredentialForAllGateways(t *testing.T) {
	now := time.Now()
	ca, cert, key := leapFixture(t, now)
	calls := map[string]int{}
	source := leapProvider{id: "coopvpn", service: "https://provider.test/service", gateways: "https://provider.test/gateways", certificate: "https://provider.test/cert"}
	client := &http.Client{Transport: leapTransport(func(req *http.Request) (*http.Response, error) {
		calls[req.URL.Path]++
		var body string
		switch req.URL.Path {
		case "/service":
			body = `{"locations":{"paris":{"country_code":"FR"}},"openvpn_configuration":` + leapTestOptions + `}`
		case "/gateways":
			body = `[{"type":"openvpn","healthy":true,"ip_addr":"8.8.8.8","location":"paris","transport":"udp","port":1194},{"type":"openvpn","healthy":true,"ip_addr":"8.8.8.8","location":"paris","transport":"tcp","port":1194}]`
		case "/cert":
			body = key + cert + ca
		default:
			t.Fatal("unexpected request")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
	})}
	servers, err := fetchLEAP(context.Background(), client, source, now)
	if err != nil || len(servers) != 2 || servers[0].ID == servers[1].ID || calls["/cert"] != 1 {
		t.Fatalf("servers=%d calls=%v error=%v", len(servers), calls, err)
	}
	for _, server := range servers {
		if server.Username != "" || server.Password != "" {
			t.Fatal("unexpected password credentials")
		}
	}
}

package vpngate

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"math/big"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func validProfile(t *testing.T) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "fixture"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	private := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}))
	return "client\ndev tun\nproto tcp\nremote 8.8.8.8 443\n<ca>\n" + cert + "</ca>\n<cert>\n" + cert + "</cert>\n<key>\n" + private + "</key>\n"
}

func TestUntrustedProfileCannotExecuteCommandsOrChangeRemote(t *testing.T) {
	raw := validProfile(t)
	server, err := Profile(raw, Server{IP: "8.8.8.8"})
	if err != nil || !strings.Contains(server.Profile, "script-security 0") || !strings.Contains(server.Profile, "dev tun0") {
		t.Fatal(server, err)
	}
	for _, extra := range []string{"up /bin/sh", "plugin /tmp/malicious.so", "config /etc/secret", "remote 1.1.1.1 443", "http-proxy 127.0.0.1 80", "script-security 2"} {
		if _, err := Profile(raw+extra+"\n", Server{IP: "8.8.8.8"}); err == nil {
			t.Fatal("accepted", extra)
		}
	}
	if _, err := Profile(strings.Replace(raw, "remote 8.8.8.8", "remote 1.1.1.1", 1), Server{IP: "8.8.8.8"}); err == nil {
		t.Fatal("feed/profile address mismatch accepted")
	}
	if _, err := Profile(raw, Server{IP: "not-an-ip"}); err == nil {
		t.Fatal("invalid address accepted")
	}
}

func TestOfficialFeedOnlyMakesCandidatesAndDeduplicates(t *testing.T) {
	raw := validProfile(t)
	row := "fixture,8.8.8.8,100,20,10000000,Country,CC,0,0,0,0,0,operator,message," + base64.StdEncoding.EncodeToString([]byte(raw)) + "\n"
	feed := "*vpn_servers\n#HostName,IP,Score,Ping,Speed,CountryLong,CountryShort,NumVpnSessions,Uptime,TotalUsers,TotalTraffic,LogType,Operator,Message,OpenVPN_ConfigData_Base64\n" + row + row + "*\n"
	servers, err := Parse(feed)
	if err != nil || len(servers) != 1 || servers[0].IP != "8.8.8.8" {
		t.Fatal(servers, err)
	}
	if _, err := Parse("<html>challenge</html>"); err == nil {
		t.Fatal("HTML accepted as official list")
	}
	for _, address := range []string{"127.0.0.1", "10.0.0.1", "169.254.169.254", "100.64.0.1", "::1", "fc00::1", "198.18.0.1"} {
		if Public(netip.MustParseAddr(address)) {
			t.Fatal("unsafe address", address)
		}
	}
}

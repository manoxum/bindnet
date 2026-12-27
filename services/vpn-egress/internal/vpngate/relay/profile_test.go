package relay

import (
	"bindnet/vpn-egress/internal/vpngate/relaytest"
	"strings"
	"testing"
)

func TestUntrustedProfileCannotExecuteCommandsOrChangeRemote(t *testing.T) {
	raw := relaytest.ValidProfile(t)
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

func TestCertificateOnlyProfilesKeepAuthenticationAndTLSRestrictions(t *testing.T) {
	raw := relaytest.ValidProfile(t) + "tls-version-min 1.2\ntls-cipher TLS-ECDHE-ECDSA-WITH-AES-256-GCM-SHA384\n"
	server, err := Profile(raw, Server{IP: "8.8.8.8", CertificateOnly: true})
	if err != nil || server.Profile == "" {
		t.Fatalf("certificate profile refused: %v", err)
	}
	for _, bad := range []string{"tls-version-min 1.0\n", "tls-cipher DEFAULT:@SECLEVEL=0\n"} {
		if _, err := Profile(raw+bad, Server{IP: "8.8.8.8", CertificateOnly: true}); err == nil {
			t.Fatal("unsupported TLS settings accepted")
		}
	}
}

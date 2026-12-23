package vpngate

import (
	"testing"
	"time"
)

func TestManagedSourcesKeepProvidersAndTransportsDistinct(t *testing.T) {
	now := time.Now()
	rows := []Server{
		{ID: "riseup-tcp", Provider: "riseup", IP: "8.8.8.8", Port: "1194", Protocol: "tcp-client"},
		{ID: "riseup-udp", Provider: "riseup", IP: "8.8.8.8", Port: "1194", Protocol: "udp"},
		{ID: "coop-tcp", Provider: "coopvpn", IP: "8.8.8.8", Port: "1194", Protocol: "tcp-client"},
	}
	var pool Pool
	pool.MergeSources(rows, nil, now)
	if len(pool.Records) != 3 {
		t.Fatal("providers or protocols merged together")
	}
	pool.Result(0, false, "failure", now)
	rows[0].ExpiresAt = now.Add(time.Hour)
	pool.MergeSources(rows, nil, now.Add(time.Minute))
	if pool.Records[0].Failures != 1 {
		t.Fatal("credential renewal lost server history")
	}
}
func TestExpiredCertificateIsNeverSelected(t *testing.T) {
	now := time.Now()
	pool := Pool{UpdatedAt: now, Records: []Record{
		{Server: Server{ID: "expired", CertificateOnly: true, ExpiresAt: now.Add(-time.Second)}, Healthy: true},
		{Server: Server{ID: "fresh", CertificateOnly: true, ExpiresAt: now.Add(time.Hour)}},
	}}
	if pool.Next(now) != 1 {
		t.Fatal("expired certificate selected")
	}
}
func TestCertificateOnlyProfilesKeepAuthenticationAndTLSRestrictions(t *testing.T) {
	raw := validProfile(t) + "tls-version-min 1.2\ntls-cipher TLS-ECDHE-ECDSA-WITH-AES-256-GCM-SHA384\n"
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

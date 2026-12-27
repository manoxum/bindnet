package pool

import (
	"bindnet/vpn-egress/internal/vpngate/relay"
	"testing"
	"time"
)

func TestManagedSourcesKeepProvidersAndTransportsDistinct(t *testing.T) {
	now := time.Now()
	rows := []relay.Server{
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
		{Server: relay.Server{ID: "expired", CertificateOnly: true, ExpiresAt: now.Add(-time.Second)}, Healthy: true},
		{Server: relay.Server{ID: "fresh", CertificateOnly: true, ExpiresAt: now.Add(time.Hour)}},
	}}
	if pool.Next(now) != 1 {
		t.Fatal("expired certificate selected")
	}
}

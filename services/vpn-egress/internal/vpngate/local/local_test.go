package local

import (
	"bindnet/vpn-egress/internal/vpngate/pool"
	"bindnet/vpn-egress/internal/vpngate/relay"
	"bindnet/vpn-egress/internal/vpngate/relaytest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestImportedProfileIsCanonicalAndNeverPretendsToBeHealthy(t *testing.T) {
	dir := t.TempDir()
	raw := relaytest.ValidProfile(t)
	server, err := ImportLocal(dir, raw)
	if err != nil || !server.Local || !strings.HasPrefix(server.ID, "local-") {
		t.Fatal("public profile import failed", err)
	}
	loaded, err := ReadLocal(dir)
	if err != nil || len(loaded) != 1 || loaded[0].IP != server.IP || loaded[0].Profile != server.Profile {
		t.Fatal("canonical local profile did not survive reload", err)
	}
	for _, extra := range []string{"up /bin/sh", "script-security 2", "plugin /tmp/evil.so", "remote 10.0.0.1 443"} {
		if _, err := ImportLocal(dir, raw+extra+"\n"); err == nil {
			t.Fatal("imported unsafe option", extra)
		}
	}
	var pool pool.Pool
	now := time.Now()
	pool.MergeSources([]relay.Server{{IP: "1.1.1.1", Port: "443"}}, loaded, now)
	if pool.Next(now) != 0 || pool.Records[0].Healthy || !pool.Records[0].CheckedAt.IsZero() {
		t.Fatal("imported candidate bypassed real health preflight")
	}
}

func TestLocalCooldownSurvivesFeedReplacementAndDoesNotChangeFeedAge(t *testing.T) {
	now := time.Now()
	local := relay.Server{ID: "local-one", IP: "8.8.8.8", Port: "443", Local: true}
	var pool pool.Pool
	pool.MergeSources([]relay.Server{{IP: "1.1.1.1", Port: "443"}}, []relay.Server{local}, now)
	pool.Result(0, false, "origin blocked this VPN exit", now)
	pool.MergeSources([]relay.Server{{IP: "9.9.9.9", Port: "443"}}, []relay.Server{local}, now.Add(time.Hour))
	if pool.Next(now.Add(time.Hour)) != 1 || pool.Records[0].Failures != 1 || pool.Records[0].RetryAt.Before(now.Add(6*time.Hour)) {
		t.Fatal("feed replacement cleared a known source block")
	}
	updated := pool.UpdatedAt
	pool.WithLocal([]relay.Server{local})
	if pool.UpdatedAt != updated {
		t.Fatal("local profile hid stale public feed")
	}
	pool.WithLocal(nil)
	if len(pool.Records) != 1 || pool.Records[0].Server.Local {
		t.Fatal("removed local profile survived restart reconciliation")
	}
}

func TestLocalProfilesDoNotFollowSymlinks(t *testing.T) {
	dir := t.TempDir()
	if err := os.Symlink("/etc/passwd", dir+"/untrusted.ovpn"); err != nil {
		t.Fatal(err)
	}
	profiles, err := ReadLocal(dir)
	if err != nil || len(profiles) != 0 {
		t.Fatal("followed a profile symlink")
	}
}

func TestImportedProfileWithHostnamePinsPublicIPv4(t *testing.T) {
	old := lookupHost
	defer func() { lookupHost = old }()
	lookupHost = func(host string) ([]string, error) {
		switch host {
		case "de1.vpn.example":
			return []string{"10.0.0.9", "2001:db8::1", "203.0.113.7"}, nil
		case "lan.vpn.example":
			return []string{"192.168.1.5"}, nil
		}
		return nil, os.ErrNotExist
	}
	raw := strings.Replace(relaytest.ValidProfile(t), "remote 8.8.8.8", "remote de1.vpn.example", 1)
	if raw == relaytest.ValidProfile(t) {
		t.Skip("o perfil de teste nao usa 8.8.8.8")
	}
	server, err := LocalProfile(raw)
	if err != nil || server.IP != "203.0.113.7" || !strings.Contains(server.Profile, "remote 203.0.113.7 ") {
		t.Fatalf("o nome devia fixar o IPv4 publico: %+v %v", server, err)
	}
	for _, host := range []string{"lan.vpn.example", "nope.vpn.example"} {
		if _, err := LocalProfile(strings.Replace(raw, "de1.vpn.example", host, 1)); err == nil {
			t.Fatal("devia recusar", host)
		}
	}
}

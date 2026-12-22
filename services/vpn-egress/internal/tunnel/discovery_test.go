package tunnel

import (
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestFailedDiscoveryPreservesPoolAndDoesNotHammerPublicFeed(t *testing.T) {
	m := New(filepath.Join(t.TempDir(), "pool.json"))
	m.pool = vpngate.Pool{UpdatedAt: time.Now().Add(-20 * time.Minute), Records: []vpngate.Record{
		{Server: vpngate.Server{IP: "8.8.8.8", Port: "443"}, Failures: 2, CheckedAt: time.Now()},
	}}
	calls := 0
	m.discover = func(context.Context) ([]vpngate.Server, error) {
		calls++
		if calls == 1 {
			return nil, errors.New("feed temporarily unavailable")
		}
		return []vpngate.Server{{IP: "8.8.8.8", Port: "443"}, {IP: "1.1.1.1", Port: "443"}}, nil
	}
	m.refresh(t.Context())
	m.refresh(t.Context())
	if calls != 1 || len(m.pool.Records) != 1 || m.pool.Records[0].Failures != 2 {
		t.Fatal("discovery failure erased candidates or retried without delay")
	}
	m.refreshAfter = time.Now().Add(-time.Second)
	m.refresh(t.Context())
	if calls != 2 || len(m.pool.Records) != 2 || m.pool.Records[0].Failures != 2 || time.Since(m.pool.UpdatedAt) > time.Minute {
		t.Fatal("successful refresh did not preserve prior health or add candidates")
	}
	m.refresh(t.Context())
	if calls != 2 {
		t.Fatal("fresh feed was fetched again")
	}
}

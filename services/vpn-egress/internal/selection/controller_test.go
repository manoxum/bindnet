package selection

import (
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"testing"
	"time"
)

func TestActiveStreamKeepsExitUntilDifferentPolicyCanAcquire(t *testing.T) {
	rotated := make(chan string, 4)
	c := New(func(reason string) { rotated <- reason })
	jp := vpngate.Server{ID: "jp", Country: "JP"}
	us := vpngate.Server{ID: "us", Country: "US"}
	c.Verified(jp)
	release, err := c.Acquire(context.Background(), Policy{Mode: "automatic"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	acquired := make(chan func(), 1)
	go func() {
		r, err := c.Acquire(ctx, Policy{Mode: "countries", Countries: []string{"us"}})
		if err == nil {
			acquired <- r
		}
	}()
	select {
	case <-rotated:
		t.Fatal("rotated an active stream")
	case <-time.After(20 * time.Millisecond):
	}
	release()
	select {
	case <-rotated:
	case <-ctx.Done():
		t.Fatal("selection did not rotate after release")
	}
	select {
	case <-acquired:
		t.Fatal("used the old wrong-country exit")
	default:
	}
	c.Verified(us)
	select {
	case release := <-acquired:
		release()
	case <-ctx.Done():
		t.Fatal("matching verified exit not leased")
	}
}

func TestSelectionCancellationAndStalePublicFeedNeverLeak(t *testing.T) {
	rotated := make(chan string, 4)
	c := New(func(reason string) { rotated <- reason })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { _, err := c.Acquire(ctx, Policy{Mode: "profile", ProfileID: "missing"}); done <- err }()
	<-rotated
	cancel()
	if <-done != context.Canceled {
		t.Fatal("cancelled policy kept waiting")
	}
	ctx, cancel = context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	go func() {
		r, err := c.Acquire(ctx, Policy{Mode: "countries", Countries: []string{"JP"}})
		if err == nil {
			r()
		}
		done <- err
	}()
	<-rotated
	c.Verified(vpngate.Server{ID: "jp", Country: "JP"})
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	pool := vpngate.Pool{UpdatedAt: time.Now().Add(-48 * time.Hour), Records: []vpngate.Record{
		{Server: vpngate.Server{ID: "public-jp", Country: "JP"}},
		{Server: vpngate.Server{ID: "upload-jp", Country: "JP", Local: true}},
		{Server: vpngate.Server{ID: "upload-us", Country: "US", Local: true}},
	}}
	if index := c.Next(pool, time.Now()); index != 1 {
		t.Fatal("selected stale feed or wrong region", index)
	}
}

func TestPolicyValidationAndExactUploadedProfile(t *testing.T) {
	for _, p := range []Policy{{Mode: "direct"}, {Mode: "profile", ProfileID: "../file"}, {Mode: "countries"}, {Mode: "countries", Countries: []string{"US", "private"}}, {Mode: "automatic", ProfileID: "upload"}} {
		if _, err := p.Normalize(); err == nil {
			t.Fatal("invalid policy accepted", p)
		}
	}
	p, err := (Policy{Mode: "countries", Countries: []string{"jp", "US", "us"}}).Normalize()
	if err != nil || len(p.Countries) != 2 || p.Countries[0] != "JP" {
		t.Fatal(p, err)
	}
	if (Policy{Mode: "profile", ProfileID: "one"}).Matches(vpngate.Server{ID: "two"}) {
		t.Fatal("specific selection used another profile")
	}
}

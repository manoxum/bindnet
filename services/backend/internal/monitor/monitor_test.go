package monitor

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckerHTTPAndTCP(t *testing.T) {
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) }))
	defer ok.Close()
	broken := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) }))
	defer broken.Close()
	c := NewChecker("")
	if _, err := c.Check(context.Background(), "http", ok.URL); err != nil {
		t.Fatalf("404 deve contar como no ar: %v", err)
	}
	if _, err := c.Check(context.Background(), "http", broken.URL); err == nil {
		t.Fatal("502 deve contar como em baixo")
	}
	host := ok.Listener.Addr().String()
	if _, err := c.Check(context.Background(), "tcp", host); err != nil {
		t.Fatalf("tcp: %v", err)
	}
	closed, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := closed.Addr().String()
	closed.Close()
	if _, err := c.Check(context.Background(), "tcp", addr); err == nil {
		t.Fatal("porta fechada deve falhar")
	}
}

func TestValidateTarget(t *testing.T) {
	good := targetRequest{Name: "Site", Kind: "http", Target: "https://app.costa.bnet", IntervalSeconds: 60}
	if msg := validateTarget(&good); msg != "" {
		t.Fatal(msg)
	}
	for _, bad := range []targetRequest{
		{Name: "x", Kind: "http", Target: "ftp://x", IntervalSeconds: 60},
		{Name: "x", Kind: "tcp", Target: "semporta", IntervalSeconds: 60},
		{Name: "x", Kind: "http", Target: "https://x", IntervalSeconds: 5},
		{Name: "", Kind: "http", Target: "https://x", IntervalSeconds: 60},
	} {
		bad := bad
		if validateTarget(&bad) == "" {
			t.Errorf("esperava erro para %+v", bad)
		}
	}
}

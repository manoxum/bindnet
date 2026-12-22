package catalog

import (
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestRefreshPreservesCandidateHistoryAndFailedRefreshPreservesCache(t *testing.T) {
	root := t.TempDir()
	old := vpngate.Server{ID: "relay", IP: "8.8.8.8", Port: "443"}
	pool := vpngate.Pool{UpdatedAt: time.Now().Add(-time.Hour), Records: []vpngate.Record{{Server: old, Failures: 3, RetryAt: time.Now().Add(time.Hour)}}}
	path := filepath.Join(root, "pool.json")
	if err := pool.Save(path); err != nil {
		t.Fatal(err)
	}
	store := New(root)
	store.discover = func(context.Context, string) ([]vpngate.Server, error) { return []vpngate.Server{old}, nil }
	if err := store.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	fresh := vpngate.Load(path)
	if fresh.Records[0].Failures != 3 || !fresh.Records[0].RetryAt.Equal(pool.Records[0].RetryAt) || !fresh.UpdatedAt.After(pool.UpdatedAt) {
		t.Fatal("refresh discarded relay history")
	}
	store.discover = func(context.Context, string) ([]vpngate.Server, error) { return nil, errors.New("offline") }
	if err := store.Refresh(context.Background()); err == nil {
		t.Fatal("failed refresh reported success")
	}
	if !vpngate.Load(path).UpdatedAt.Equal(fresh.UpdatedAt) {
		t.Fatal("failed refresh changed cache")
	}
}

func TestRefreshWaitIsCancellableAndDoesNotBlockOverview(t *testing.T) {
	store := New(t.TempDir())
	entered := make(chan struct{})
	release := make(chan struct{})
	store.discover = func(ctx context.Context, _ string) ([]vpngate.Server, error) {
		close(entered)
		select {
		case <-release:
			return []vpngate.Server{}, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	result := make(chan error, 1)
	go func() { result <- store.Refresh(context.Background()) }()
	<-entered
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := store.Refresh(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("refresh wait ignored cancellation: %v", err)
	}
	if _, err := store.Providers(); err != nil {
		t.Fatal(err)
	}
	close(release)
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}

package providers

import (
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"fmt"
	"time"
)

func Discover(ctx context.Context) ([]vpngate.Server, error) {
	return discover(ctx, map[string]bool{"vpngate": true, "vpnbook": true})
}

func DiscoverEnabled(ctx context.Context, root string) ([]vpngate.Server, error) {
	preferenceMu.Lock()
	values, err := loadPreferences(root)
	preferenceMu.Unlock()
	if err != nil {
		return nil, err
	}
	return discover(ctx, values)
}

func discover(ctx context.Context, enabled map[string]bool) ([]vpngate.Server, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	type result struct {
		servers []vpngate.Server
		err     error
	}
	gate, book := make(chan result, 1), make(chan result, 1)
	go func() {
		if !enabled["vpngate"] {
			gate <- result{}
			return
		}
		s, e := vpngate.Discover(ctx)
		gate <- result{s, e}
	}()
	go func() {
		if !enabled["vpnbook"] {
			book <- result{}
			return
		}
		s, e := vpnbook(ctx)
		book <- result{s, e}
	}()
	b, g := <-book, <-gate
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	servers := append(b.servers, g.servers...)
	if !enabled["vpngate"] && !enabled["vpnbook"] {
		return servers, nil
	}
	if len(servers) == 0 {
		return nil, fmt.Errorf("public relay providers unavailable")
	}
	return servers, nil
}

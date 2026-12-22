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

// Progress recebe o estado de cada provedor durante a descoberta
// (state: running, done ou error; count so em done).
type Progress func(id, state string, count int, err error)

// DiscoverProgress consulta os provedores ativos em paralelo e devolve o que
// conseguiu: um provedor lento ou em falha nao descarta o resultado do outro.
// So falha se nenhum servidor chegou e pelo menos um provedor estava ativo.
func DiscoverProgress(ctx context.Context, root string, progress Progress) ([]vpngate.Server, error) {
	preferenceMu.Lock()
	enabled, err := loadPreferences(root)
	preferenceMu.Unlock()
	if err != nil {
		return nil, err
	}
	return discoverEach(ctx, enabled, progress)
}

func discover(ctx context.Context, enabled map[string]bool) ([]vpngate.Server, error) {
	return discoverEach(ctx, enabled, nil)
}

type outcome struct {
	servers []vpngate.Server
	err     error
}

func discoverEach(ctx context.Context, enabled map[string]bool, progress Progress) ([]vpngate.Server, error) {
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	report := func(id, state string, count int, err error) {
		if progress != nil {
			progress(id, state, count, err)
		}
	}
	sources := []struct {
		id  string
		run func(context.Context) ([]vpngate.Server, error)
	}{{"vpngate", vpngate.Discover}, {"vpnbook", vpnbook}}
	results := make(map[string]chan outcome)
	active := 0
	for _, source := range sources {
		if !enabled[source.id] {
			continue
		}
		active++
		ch := make(chan outcome, 1)
		results[source.id] = ch
		report(source.id, "running", 0, nil)
		go func(id string, run func(context.Context) ([]vpngate.Server, error)) {
			servers, err := run(ctx)
			if err != nil {
				report(id, "error", 0, err)
			} else {
				report(id, "done", len(servers), nil)
			}
			ch <- outcome{servers, err}
		}(source.id, source.run)
	}
	servers := []vpngate.Server{}
	var last error
	for _, source := range sources {
		if ch := results[source.id]; ch != nil {
			out := <-ch
			servers = append(servers, out.servers...)
			if out.err != nil {
				last = out.err
			}
		}
	}
	if active > 0 && len(servers) == 0 {
		if last == nil {
			last = fmt.Errorf("public relay providers unavailable")
		}
		return nil, last
	}
	return servers, nil
}

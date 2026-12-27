package tunnel

import (
	"bindnet/vpn-egress/internal/tunnel/probe"
	"bindnet/vpn-egress/internal/vpngate"
	"context"
	"net/http"
	"path/filepath"
	"time"
)

func (m *Manager) refresh(ctx context.Context) {
	m.mu.Lock()
	now := time.Now()
	stale := now.Sub(m.pool.UpdatedAt) > 15*time.Minute && !now.Before(m.refreshAfter)
	if stale {
		m.refreshAfter = now.Add(time.Minute)
	}
	m.mu.Unlock()
	if !stale {
		return
	}
	servers, err := m.discover(ctx)
	dir := filepath.Join(m.dataRoot, "profiles")
	if err == nil {
		err = vpngate.RefreshAccounts(dir, servers)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err != nil {
		m.lastError = err.Error()
		return
	}
	local, _ := vpngate.ReadLocal(dir)
	if m.profiles != nil {
		uploaded, _ := m.profiles.Servers()
		local = append(local, uploaded...)
	}
	m.pool.MergeSources(servers, local, time.Now())
	_ = m.pool.Save(m.path)
}

func (m *Manager) reloadLocal() {
	local, err := vpngate.ReadLocal(filepath.Join(m.dataRoot, "profiles"))
	if err != nil {
		return
	}
	if m.profiles != nil {
		uploaded, err := m.profiles.Servers()
		if err != nil {
			return
		}
		local = append(local, uploaded...)
	}
	m.mu.Lock()
	cache := vpngate.Load(filepath.Join(m.dataRoot, "pool.json"))
	if cache.UpdatedAt.After(m.pool.UpdatedAt) {
		feed := []vpngate.Server{}
		for _, record := range cache.Records {
			if !record.Server.Local {
				feed = append(feed, record.Server)
			}
		}
		m.pool.MergeSources(feed, local, cache.UpdatedAt)
	} else {
		m.pool.WithLocal(local)
	}
	m.mu.Unlock()
}

func (m *Manager) Run(ctx context.Context) {
	if m.initialError != nil {
		m.mu.Lock()
		m.lastError = m.initialError.Error()
		m.mu.Unlock()
		return
	}
	defer m.invalidate()
	direct := &http.Client{Timeout: 15 * time.Second, Transport: &http.Transport{Proxy: nil},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	defer direct.CloseIdleConnections()
	baseline, baselineError := probe.ExternalIP(ctx, direct)
	for baselineError != nil {
		m.mu.Lock()
		m.lastError = "baseline IP probe failed; target access remains disabled"
		m.mu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-time.After(30 * time.Second):
		}
		baseline, baselineError = probe.ExternalIP(ctx, direct)
	}
	for ctx.Err() == nil {
		m.reloadLocal()
		m.mu.Lock()
		hasCandidate := m.nextCandidate() >= 0
		m.mu.Unlock()
		if !hasCandidate {
			m.refresh(ctx)
		}
		m.mu.Lock()
		index := m.pool.Next(time.Now())
		if m.selection != nil {
			index = m.nextCandidate()
		}
		var server vpngate.Server
		if index >= 0 {
			server = m.pool.Records[index].Server
		}
		m.mu.Unlock()
		if index < 0 {
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Minute):
				continue
			}
		}
		err := m.connect(ctx, index, server, baseline)
		m.client.CloseIdleConnections()
		m.mu.Lock()
		m.ready, m.current, m.exitIP = false, -1, ""
		// Parar o worker (fim de um teste, rotacao, paragem) cancela o contexto: isso
		// nao e uma falha do servidor e nao pode apagar um veredicto saudavel.
		if err != nil && ctx.Err() == nil && err.Error() != "VPN selection changed" {
			m.lastError = err.Error()
			m.pool.Result(index, false, err.Error(), time.Now())
		}
		_ = m.pool.Save(m.path)
		m.mu.Unlock()
	}
}

package tunnel

import (
	"bindnet/vpn-egress/internal/providers"
	"time"
)

func (m *Manager) Status() map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	rows := []map[string]any{}
	tested, healthy := 0, 0
	for index, r := range m.pool.Records {
		if !r.CheckedAt.IsZero() {
			tested++
		}
		currentHealth := m.ready && index == m.current && r.Healthy && time.Since(r.CheckedAt) < time.Minute
		if currentHealth {
			healthy++
		}
		rows = append(rows, map[string]any{"id": r.Server.ID, "country": r.Server.Country, "healthy": currentHealth,
			"provider": providers.ID(r.Server), "ip": r.Server.IP, "protocol": r.Server.Protocol, "port": r.Server.Port,
			"score": r.Server.Score, "speed": r.Server.Speed,
			"checkedAt": r.CheckedAt, "retryAt": r.RetryAt, "failures": r.Failures, "error": r.Error})
	}
	status := map[string]any{"ready": m.ready && time.Since(m.verifiedAt) < time.Minute, "generation": m.generation, "verifiedAt": m.verifiedAt, "candidates": len(rows), "tested": tested, "healthy": healthy, "exitIP": m.exitIP, "error": m.lastError, "updatedAt": m.pool.UpdatedAt, "servers": rows,
		"device": m.routing.Device, "connectedAt": m.connectedAt, "uptimeSeconds": int64(0), "currentServerId": "", "currentCountry": ""}
	if m.ready && m.current >= 0 && m.current < len(m.pool.Records) {
		status["currentServerId"] = m.pool.Records[m.current].Server.ID
		status["currentCountry"] = m.pool.Records[m.current].Server.Country
		status["uptimeSeconds"] = int64(time.Since(m.connectedAt).Seconds())
	}
	return status
}

func (m *Manager) RetryCandidate(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for index := range m.pool.Records {
		r := &m.pool.Records[index]
		if r.Server.ID == id {
			r.RetryAt = time.Time{}
			if index != m.current {
				r.Healthy = false
			}
			return true
		}
	}
	return false
}

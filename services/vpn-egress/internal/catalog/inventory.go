package catalog

import (
	"bindnet/vpn-egress/internal/providers"
	"bindnet/vpn-egress/internal/vpngate"
	"encoding/json"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Server struct {
	ID        string    `json:"id"`
	Provider  string    `json:"provider"`
	Country   string    `json:"country"`
	IP        string    `json:"ip"`
	Protocol  string    `json:"protocol"`
	Port      string    `json:"port"`
	Score     int64     `json:"score"`
	Speed     int64     `json:"speed"`
	Enabled   bool      `json:"enabled"`
	Healthy   bool      `json:"healthy"`
	CheckedAt time.Time `json:"checkedAt"`
	RetryAt   time.Time `json:"retryAt"`
	Failures  int       `json:"failures"`
	Error     string    `json:"error,omitempty"`
}

func (s *Store) Servers(status map[string]any) []Server {
	s.mu.Lock()
	pool := vpngate.Load(filepath.Join(s.root, "pool.json"))
	s.mu.Unlock()
	rows := map[string]Server{}
	for _, record := range pool.Records {
		server := record.Server
		if strings.HasPrefix(server.ID, "upload-") {
			continue
		}
		rows[server.ID] = Server{ID: server.ID, Provider: providers.ID(server), Country: server.Country,
			IP: server.IP, Protocol: server.Protocol, Port: server.Port, Score: server.Score, Speed: server.Speed,
			CheckedAt: record.CheckedAt, RetryAt: record.RetryAt, Failures: record.Failures, Error: record.Error}
	}
	workers, _ := status["workers"].([]map[string]any)
	for _, worker := range workers {
		servers, _ := worker["servers"].([]map[string]any)
		for _, values := range servers {
			// Decode only an explicit public projection; private profiles never enter it.
			data, _ := json.Marshal(values)
			var row Server
			if json.Unmarshal(data, &row) != nil || row.ID == "" || strings.HasPrefix(row.ID, "upload-") {
				continue
			}
			if row.Provider == "" {
				row.Provider = "vpngate"
			}
			old, exists := rows[row.ID]
			if !exists || row.CheckedAt.After(old.CheckedAt) || row.Healthy {
				row.Healthy = row.Healthy || old.Healthy
				rows[row.ID] = row
			}
		}
	}
	preferences, err := s.Providers()
	enabled := map[string]bool{}
	for _, provider := range preferences {
		enabled[provider.ID] = provider.Enabled
	}
	result := []Server{}
	for _, row := range rows {
		value, managed := enabled[row.Provider]
		row.Enabled = (!managed || value) && (err == nil || row.Provider == "manual")
		result = append(result, row)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Healthy != result[j].Healthy {
			return result[i].Healthy
		}
		if result[i].Score != result[j].Score {
			return result[i].Score > result[j].Score
		}
		return result[i].ID < result[j].ID
	})
	return result
}

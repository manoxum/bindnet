// Package pool guarda os servidores candidatos e o historico de saude de cada um.
package pool

import (
	"bindnet/vpn-egress/internal/vpngate/relay"
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type Record struct {
	Server             relay.Server
	CheckedAt, RetryAt time.Time
	Healthy            bool
	Failures           int
	Error              string
}

type Pool struct {
	UpdatedAt time.Time
	Records   []Record
}

func (p *Pool) Merge(servers []relay.Server, now time.Time) {
	old := map[string]Record{}
	for _, r := range p.Records {
		old[identity(r.Server)] = r
	}
	next := make([]Record, 0, len(servers))
	for _, server := range servers {
		r := old[identity(server)]
		r.Server = server
		next = append(next, r)
	}
	p.Records, p.UpdatedAt = next, now
}

func (p *Pool) Next(now time.Time) int {
	if now.Sub(p.UpdatedAt) > 24*time.Hour {
		return -1
	}
	next := -1
	for i, r := range p.Records {
		if now.Before(r.RetryAt) || (!r.Server.ExpiresAt.IsZero() && !now.Before(r.Server.ExpiresAt)) {
			continue
		}
		if next < 0 || rank(r) < rank(p.Records[next]) ||
			rank(r) == rank(p.Records[next]) && r.CheckedAt.Before(p.Records[next].CheckedAt) {
			next = i
		}
	}
	return next
}

func rank(r Record) int {
	if r.Healthy {
		return 0
	}
	if r.CheckedAt.IsZero() {
		if r.Server.Local {
			return 1
		}
		return 2
	}
	return 3
}

func (p *Pool) Result(index int, healthy bool, reason string, now time.Time) {
	r := &p.Records[index]
	r.CheckedAt, r.Healthy, r.Error = now, healthy, reason
	if healthy {
		r.Failures, r.RetryAt = 0, time.Time{}
		return
	}
	r.Failures++
	wait := min(time.Hour, time.Duration(r.Failures)*5*time.Minute)
	if reason == "origin blocked this VPN exit" {
		wait = 6 * time.Hour
	} else if reason == "origin APIs unavailable on this VPN exit" {
		wait = 30 * time.Minute
	}
	r.RetryAt = now.Add(wait)
}

func Load(path string) Pool {
	var p Pool
	data, err := os.ReadFile(path)
	if err == nil && len(data) <= 8<<20 {
		_ = json.Unmarshal(data, &p)
	}
	return p
}

func (p *Pool) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err = os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

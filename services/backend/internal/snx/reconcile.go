package snx

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"slices"
	"time"
)

func (s *Steerer) Reconcile(ctx context.Context) {
	s.apply.Lock()
	defer s.apply.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	access, err := s.access(ctx)
	if err != nil {
		s.report(nil, "falha ao ler quem tem acesso", err)
		return
	}
	// Sem servico ou sem ligacao nao ha redes: o encaminhamento sai.
	networks := s.networks(ctx)

	s.mu.Lock()
	iface, clients, active := s.iface, s.clients, s.active
	if time.Since(s.seen) > seenFor {
		clients = nil
	}
	s.mu.Unlock()
	addresses := []string{}
	for _, c := range clients {
		if c.IP != "" && slices.Contains(access.MACs, c.MAC) && !slices.Contains(addresses, c.IP) {
			addresses = append(addresses, c.IP)
		}
	}
	wanted := len(networks) > 0 && (access.Host || len(addresses) > 0)
	if !wanted && !active {
		s.report([]Conflict{}, "", nil)
		return
	}
	var reply struct {
		Conflicts []Conflict `json:"conflicts"`
	}
	err = s.worker.Call(ctx, http.MethodPost, "/vpn/snx/apply", map[string]any{
		"interface": iface, "gateway": s.gate, "networks": networks, "clients": addresses, "host": access.Host,
	}, &reply)
	s.mu.Lock()
	s.active = wanted || err != nil && active
	s.mu.Unlock()
	if err != nil {
		s.report(nil, "o worker nao aplicou o encaminhamento", err)
		return
	}
	s.report(reply.Conflicts, "", nil)
}

func (s *Steerer) networks(ctx context.Context) []string {
	code, _, data, err := s.service.Raw(ctx, http.MethodGet, "/snx", nil)
	var status struct {
		State    string   `json:"state"`
		Networks []string `json:"networks"`
	}
	if err != nil || code != http.StatusOK || json.Unmarshal(data, &status) != nil || status.State != "connected" {
		return []string{}
	}
	return append([]string{}, status.Networks...)
}

// report guarda o resultado e so regista no log quando muda.
func (s *Steerer) report(conflicts []Conflict, problem string, err error) {
	if err != nil {
		problem = fmt.Sprintf("%s: %v", problem, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if problem != "" && problem != s.problem {
		log.Printf("[backend] snx: %s", problem)
	}
	s.conflicts, s.problem = conflicts, problem
}

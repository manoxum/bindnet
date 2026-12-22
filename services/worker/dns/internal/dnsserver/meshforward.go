package dnsserver

import (
	"log"
	"net"
	"sort"
	"sync"
	"time"

	"github.com/miekg/dns"

	"bindnet/dns-provider/internal/core"
)

// Encaminhamento para um vizinho da malha com varios canais (IPs): tenta os
// canais por ordem e passa ao seguinte quando um nao responde. Um canal que
// falhou fica no fim da fila durante hopPenalty, para as consultas
// seguintes irem logo para um canal vivo (o poll de 15s reordena depois).

const (
	hopTimeout = 2 * time.Second
	hopPenalty = 30 * time.Second
)

type hopHealth struct {
	mu          sync.Mutex
	failedUntil map[string]time.Time
}

var meshHops = &hopHealth{failedUntil: map[string]time.Time{}}

// order devolve os canais com os penalizados no fim (ordem estavel).
func (h *hopHealth) order(hops []string, now time.Time) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	ordered := append([]string(nil), hops...)
	penalized := func(hop string) bool { return now.Before(h.failedUntil[hop]) }
	sort.SliceStable(ordered, func(i, j int) bool {
		return !penalized(ordered[i]) && penalized(ordered[j])
	})
	return ordered
}

func (h *hopHealth) fail(hop string, now time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.failedUntil[hop] = now.Add(hopPenalty)
}

func (h *hopHealth) ok(hop string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.failedUntil, hop)
}

// forwardMesh encaminha a consulta pelos canais do proximo salto.
func forwardMesh(w dns.ResponseWriter, r *dns.Msg, hops []string) {
	client := &dns.Client{Timeout: hopTimeout}
	for _, hop := range meshHops.order(hops, time.Now()) {
		if core.IsGatewayAddress(hop) {
			continue // gateway Pangolin so leva HTTP(S); o DNS fica nos canais diretos
		}
		resp, _, err := client.Exchange(r, dnsUpstreamForNextHop(hop))
		if err != nil {
			meshHops.fail(hop, time.Now())
			log.Printf("[dns-provider] canal %s da malha nao respondeu (%v); a tentar o proximo", hop, err)
			continue
		}
		meshHops.ok(hop)
		_ = w.WriteMsg(resp)
		return
	}
	writeServerFailure(w, r)
}

func dnsUpstreamForNextHop(nextHop string) string {
	if host, _, err := net.SplitHostPort(nextHop); err == nil {
		return net.JoinHostPort(host, "53")
	}
	return net.JoinHostPort(nextHop, "53")
}

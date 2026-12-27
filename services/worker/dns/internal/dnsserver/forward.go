package dnsserver

import (
	"log"
	"time"

	"github.com/miekg/dns"
)

// forwardVia encaminha a consulta para a lista de upstreams informada,
// usando o primeiro que responder - mesmo comportamento do antigo
// "forward . 8.8.8.8 1.1.1.1" do Corefile quando upstreams e
// upstreamServers (nomes fora de qualquer zona conhecida), ou um proxy de
// um unico salto quando upstreams e o proximo salto da malha (zones.Remote).
func forwardVia(w dns.ResponseWriter, r *dns.Msg, upstreams []string) {
	client := &dns.Client{Timeout: 3 * time.Second}
	var lastErr error
	for _, upstream := range upstreams {
		resp, _, err := client.Exchange(r, upstream)
		if err != nil {
			lastErr = err
			continue
		}
		_ = w.WriteMsg(resp)
		return
	}
	msg := new(dns.Msg)
	msg.SetReply(r)
	msg.Rcode = dns.RcodeServerFailure
	_ = w.WriteMsg(msg)
	if lastErr != nil {
		log.Printf("[dns-provider] erro ao encaminhar consulta para %v: %v", upstreams, lastErr)
	}
}

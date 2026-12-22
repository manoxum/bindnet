// Package dnsserver expoe os handlers UDP:53 do dns-provider: classifica
// cada consulta via pacote zones e responde localmente, encaminha ao
// proximo salto da malha ou ao DNS publico conforme o caso.
package dnsserver

import (
	"log"
	"net"
	"os"
	"strings"
	"time"

	"github.com/miekg/dns"

	"bindnet/dns-provider/internal/blocklist"
	"bindnet/dns-provider/internal/core"
	"bindnet/dns-provider/internal/querylog"
	"bindnet/dns-provider/internal/zones"
)

var upstreamServers = []string{"8.8.8.8:53", "1.1.1.1:53"}

// debugQueries=true (env DNS_DEBUG_QUERIES) loga toda consulta publica de
// cliente do hotspot com a decisao (BLOCK/allow) - ferramenta de
// diagnostico para ver se um dominio esta chegando ao resolver (e sendo
// bloqueado) ou se o cliente esta desviando por DoH/DoT.
var debugQueries = os.Getenv("DNS_DEBUG_QUERIES") == "true"

// NewHandler devolve o handler dns.HandlerFunc para uma view especifica -
// cada listener (ver cmd/dns-provider/main.go) usa sua propria instancia,
// entao o handler ja sabe, por closure, qual resposta fixa dar para
// containers/hotspot e so precisa de logica extra (Postgres+Redis) para a
// view do host.
func NewHandler(cfg *core.Config, v core.View, responseIP string, blocks *blocklist.Store) dns.HandlerFunc {
	return func(w dns.ResponseWriter, r *dns.Msg) {
		if len(r.Question) != 1 {
			forwardVia(w, r, upstreamServers)
			return
		}
		question := r.Question[0]
		name := strings.ToLower(question.Name)

		zone, kind, nextHops := zones.For(name, cfg)
		switch kind {
		case zones.None:
			// Bloqueio de conteudo por dominio (planos vinculados ao
			// cliente de origem): so dominios publicos passam por aqui;
			// cliente sem plano nao casa nada e segue o fluxo normal.
			if blocks != nil && blocks.Blocked(remoteIP(w), name) {
				if debugQueries && v == core.ViewHotspot {
					log.Printf("[dns-provider] BLOCK %s %s", remoteIP(w), name)
				}
				querylog.Mark(w, "blocked")
				writeNXDomain(w, r)
				return
			}
			if debugQueries && v == core.ViewHotspot {
				log.Printf("[dns-provider] allow %s %s", remoteIP(w), name)
			}
			querylog.Mark(w, "public")
			forwardVia(w, r, upstreamServers)
			return
		case zones.MeshUnknown:
			msg := new(dns.Msg)
			msg.SetReply(r)
			msg.Rcode = dns.RcodeNameError
			_ = w.WriteMsg(msg)
			return
		case zones.Remote:
			querylog.Mark(w, "mesh")
			forwardMesh(w, r, nextHops)
			return
		case zones.LocalWildcard:
			// Casou so pelo curinga de TLD local. Para clientes do hotspot
			// isso e quase sempre um dominio publico bloqueado que o SO
			// reanexou o search-domain (ex.: "xvideos.com.local") - devolve
			// NXDOMAIN para nao cair no gateway/painel. Uma zona com IP
			// explicito ou um TLD estatico e intencao do operador e passa.
			isConfigured, err := zones.HasConfiguredAddress(cfg, name)
			if err != nil {
				log.Printf("[dns-provider] erro ao verificar registro explicito %s: %v", name, err)
				writeServerFailure(w, r)
				return
			}
			if v == core.ViewHotspot && !isConfigured {
				writeNXDomain(w, r)
				return
			}
		}

		msg := new(dns.Msg)
		msg.SetReply(r)
		msg.Authoritative = true

		switch question.Qtype {
		case dns.TypeA:
			ip, err := zones.AnswerIPFor(cfg, v, kind, name, responseIP)
			if err != nil {
				log.Printf("[dns-provider] erro ao resolver %s: %v", name, err)
				msg.Rcode = dns.RcodeServerFailure
				_ = w.WriteMsg(msg)
				return
			}
			// Nome remoto pelo tunel local: TTL curto, para o cliente voltar a
			// perguntar quando o tunel cair e o nome passar a ser encaminhado.
			ttl := uint32(3600)
			if kind == zones.Tunneled {
				ttl = 60
			}
			msg.Answer = append(msg.Answer, &dns.A{
				Hdr: dns.RR_Header{Name: question.Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: ttl},
				A:   ip,
			})
		case dns.TypeSOA:
			msg.Answer = append(msg.Answer, localSOA(zone))
		default:
			// AAAA/ANY/etc no zona local: o nome EXISTE (tem registro A),
			// so nao ha dados desse tipo (o stack nao tem IPv6 nem faz
			// split-horizon multi-tipo) -> NOERROR sem resposta (NODATA),
			// com o SOA no authority para cache negativo. NXDOMAIN aqui
			// quebrava resolvers musl (Alpine: ping, wget...), que
			// descartam o A valido se QUALQUER consulta paralela
			// (A/AAAA) voltar NXDOMAIN.
			msg.Ns = append(msg.Ns, localSOA(zone))
		}

		_ = w.WriteMsg(msg)
	}
}

// remoteIP extrai o IP de origem da consulta (sem a porta) - e por ele
// que o bloqueio de conteudo resolve qual plano vale.
func remoteIP(w dns.ResponseWriter) string {
	addr := w.RemoteAddr()
	if addr == nil {
		return ""
	}
	if host, _, err := net.SplitHostPort(addr.String()); err == nil {
		return host
	}
	return addr.String()
}

// writeNXDomain responde NXDOMAIN (sinkhole do bloqueio de conteudo) -
// mesma resposta usada para mesh desconhecido.
func writeNXDomain(w dns.ResponseWriter, r *dns.Msg) {
	msg := new(dns.Msg)
	msg.SetReply(r)
	msg.Rcode = dns.RcodeNameError
	_ = w.WriteMsg(msg)
}

func writeServerFailure(w dns.ResponseWriter, r *dns.Msg) {
	msg := new(dns.Msg)
	msg.SetReply(r)
	msg.Rcode = dns.RcodeServerFailure
	_ = w.WriteMsg(msg)
}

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

func Serve(addr string, handler dns.HandlerFunc) error {
	mux := dns.NewServeMux()
	mux.HandleFunc(".", handler)
	server := &dns.Server{Addr: addr, Net: "udp", Handler: mux}
	log.Printf("[dns-provider] escutando em %s", addr)
	return server.ListenAndServe()
}

// localSOA e o SOA sintetico minimo das zonas locais - usado como resposta
// a consultas SOA e como authority das respostas NODATA.
func localSOA(zone string) *dns.SOA {
	return &dns.SOA{
		Hdr:     dns.RR_Header{Name: dns.Fqdn(zone), Rrtype: dns.TypeSOA, Class: dns.ClassINET, Ttl: 3600},
		Ns:      "ns." + dns.Fqdn(zone),
		Mbox:    "hostmaster." + dns.Fqdn(zone),
		Serial:  1,
		Refresh: 7200,
		Retry:   3600,
		Expire:  86400,
		Minttl:  60,
	}
}

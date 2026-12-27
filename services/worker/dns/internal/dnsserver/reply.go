package dnsserver

import "github.com/miekg/dns"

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

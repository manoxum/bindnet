// Package zonecheck diz se um dominio publicado resolve para este Bindnet e sugere
// nomes nas zonas locais.
package zonecheck

import (
	"strings"
)

// DomainCheck diz se um dominio publicado vai resolver para este Bindnet.
// O dns-provider responde localmente a qualquer nome sob um TLD local
// (DNS_LOCAL_TLDS) e aos server_name do nginx dentro de DOMAINS; fora
// disso, o nome segue para o DNS publico e o site so funciona se esse DNS
// apontar para aqui.
type DomainCheck struct {
	Domain string `json:"domain"`
	Local  bool   `json:"local"`
	Zone   string `json:"zone,omitempty"`
	Reason string `json:"reason"`
}

func hasSuffix(name, suffix string) bool {
	return name == suffix || strings.HasSuffix(name, "."+suffix)
}

func CheckDomains(domains, tlds, discover []string) []DomainCheck {
	out := make([]DomainCheck, 0, len(domains))
	for _, domain := range domains {
		name := strings.TrimPrefix(domain, "*.")
		check := DomainCheck{Domain: domain, Reason: "fora das zonas locais do Bindnet: precisa de DNS público a apontar para este servidor"}
		best := ""
		for _, tld := range tlds {
			if hasSuffix(name, tld) && len(tld) > len(best) {
				best = tld
			}
		}
		if best != "" {
			check.Local, check.Zone, check.Reason = true, best, "zona local "+best+": resolve para este servidor em toda a rede"
		} else {
			for _, zone := range discover {
				if hasSuffix(name, zone) {
					check.Local, check.Zone, check.Reason = true, zone, "malha "+zone+": anunciado pelo server_name do site"
					break
				}
			}
		}
		out = append(out, check)
	}
	return out
}

// SuggestDomain propoe <servico>.<stack>.<primeira zona local>.
func SuggestDomain(service, stack string, tlds []string) string {
	if len(tlds) == 0 {
		return ""
	}
	clean := func(v string) string {
		v = strings.ToLower(v)
		var b strings.Builder
		for _, r := range v {
			if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
				b.WriteRune(r)
			} else {
				b.WriteByte('-')
			}
		}
		return strings.Trim(b.String(), "-")
	}
	parts := []string{}
	for _, p := range []string{clean(service), clean(stack)} {
		if p != "" && len(p) <= 63 {
			parts = append(parts, p)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	zone := tlds[0]
	for _, t := range tlds {
		if t == "local.com" {
			zone = t
		}
	}
	return strings.Join(parts, ".") + "." + zone
}

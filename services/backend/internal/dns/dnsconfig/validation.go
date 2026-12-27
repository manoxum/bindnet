package dnsconfig

import (
	"fmt"
	"strings"

	"bindnet/backend/internal/dns/names"
)

// Validacao de DNS_LOCAL_TLDS e DOMAINS com as mesmas regras que o
// dns-provider aplica no boot (services/worker/dns/config.go). Sem esta
// checagem, o painel gravava no .env um valor que o dns-provider rejeita
// como erro fatal, deixando o container em loop de restart e derrubando
// toda a resolucao local.
//
// Um "TLD local" pode ser um label simples ("local") ou um sufixo com
// varios labels ("local.com", "a.b.local"): qualquer nome que termine
// nesse sufixo resolve como zona local. Prefixos "*."/"**."/"." sao
// descartados por names.NormalizeZone.

func ValidateLocalTLDs(raw string) error {
	valid := 0
	for _, part := range splitDNSList(raw) {
		tld := names.NormalizeZone(part)
		if tld == "" {
			continue
		}
		if !names.ValidDomain(tld) {
			return fmt.Errorf("TLD local invalido: '%s' - cada label usa apenas letras minusculas, numeros e hifen (sem hifen nas pontas)", strings.TrimSpace(part))
		}
		valid++
	}
	if valid == 0 {
		return fmt.Errorf("DNS_LOCAL_TLDS deve conter pelo menos um TLD valido")
	}
	return nil
}

// ValidateDomains aceita lista vazia (desliga o discover mode).
func ValidateDomains(raw string) error {
	for _, part := range splitDNSList(raw) {
		domain := names.NormalizeZone(part)
		if domain == "" {
			continue
		}
		if !names.ValidDomain(domain) {
			return fmt.Errorf("dominio invalido em DOMAINS: '%s' - cada label usa apenas letras minusculas, numeros e hifen (sem hifen nas pontas)", strings.TrimSpace(part))
		}
	}
	return nil
}

func splitDNSList(raw string) []string {
	return strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == ';' || r == ' ' })
}

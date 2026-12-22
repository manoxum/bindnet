// Package exposure publica servicos locais (sites do nginx-ui) na malha
// Bindnet com um nome sob a zona da malha deste no (DOMAINS), por exemplo
// tomatos.xcosta.bnet.com. O DNS ja resolve qualquer nome dessa zona para
// este no e a malha ja anuncia a zona aos vizinhos; aqui so se cria o site
// nginx que atende o nome novo, repassando ao servico original.
package exposure

import (
	"errors"
	"regexp"
	"sort"
	"strings"
)

var dnsLabel = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

// internalServices nunca entram na exposicao automatica: painel, nginx-ui
// e MinIO so sao expostos se o operador pedir explicitamente.
var internalServices = map[string]bool{
	"bindnet.local.com": true, "admin.bindnet.local.com": true,
	"nginx.local.com": true, "minio.local.com": true,
}

func splitList(raw string) []string {
	return strings.FieldsFunc(strings.ToLower(raw), func(r rune) bool {
		return r == ',' || r == ';' || r == ' ' || r == '\n' || r == '\t'
	})
}

func normalizeZone(value string) string {
	return strings.TrimSuffix(strings.TrimLeft(strings.TrimSpace(value), "*."), ".")
}

// MeshZones devolve as zonas da malha que este no possui (entradas de
// DOMAINS com pelo menos um ponto, as mesmas que o dns-provider anuncia).
func MeshZones(domains string) []string {
	seen := map[string]bool{}
	zones := []string{}
	for _, raw := range splitList(domains) {
		zone := normalizeZone(raw)
		if !strings.Contains(zone, ".") || !validName(zone) || seen[zone] {
			continue
		}
		seen[zone] = true
		zones = append(zones, zone)
	}
	return zones
}

// validName aceita um nome DNS com um ou mais rotulos validos.
func validName(name string) bool {
	if name == "" || len(name) > 253 {
		return false
	}
	for _, label := range strings.Split(name, ".") {
		if !dnsLabel.MatchString(label) {
			return false
		}
	}
	return true
}

// BuildFQDN junta o nome escolhido (um ou mais rotulos) com a zona da malha.
func BuildFQDN(name, zone string) (string, error) {
	name = strings.Trim(strings.ToLower(strings.TrimSpace(name)), ".")
	zone = normalizeZone(strings.ToLower(zone))
	if !validName(name) {
		return "", errors.New("nome inválido: use letras minúsculas, números e hífens (ex.: tomatos ou admin.drcae)")
	}
	if !validName(zone) || !strings.Contains(zone, ".") {
		return "", errors.New("zona da malha inválida")
	}
	fqdn := name + "." + zone
	if len(fqdn) > 253 {
		return "", errors.New("nome demasiado longo")
	}
	return fqdn, nil
}

// AutoName deriva o nome automatico de um servico: a parte antes do TLD
// local mais especifico (admin.drcae.local.com com TLD local.com ->
// admin.drcae). Devolve false se o servico nao estiver sob nenhum TLD local.
func AutoName(service string, localTLDs []string) (string, bool) {
	tlds := append([]string(nil), localTLDs...)
	sort.Slice(tlds, func(i, j int) bool { return len(tlds[i]) > len(tlds[j]) })
	for _, raw := range tlds {
		tld := normalizeZone(raw)
		if tld == "" || !strings.HasSuffix(service, "."+tld) {
			continue
		}
		name := strings.TrimSuffix(service, "."+tld)
		return name, validName(name)
	}
	return "", false
}

// LocalTLDs le DNS_LOCAL_TLDS ja normalizado.
func LocalTLDs(raw string) []string {
	tlds := []string{}
	for _, value := range splitList(raw) {
		if tld := normalizeZone(value); tld != "" {
			tlds = append(tlds, tld)
		}
	}
	return tlds
}

// inZone informa se name ja esta dentro de uma das zonas (nao reexpor).
func inZone(name string, zones []string) bool {
	for _, zone := range zones {
		if name == zone || strings.HasSuffix(name, "."+zone) {
			return true
		}
	}
	return false
}

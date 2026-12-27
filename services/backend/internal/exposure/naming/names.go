// Package naming calcula e valida os nomes com que os servicos locais entram na malha.
package naming

import (
	"errors"
	"regexp"
	"strings"
)

var dnsLabel = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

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
		if !strings.Contains(zone, ".") || !ValidName(zone) || seen[zone] {
			continue
		}
		seen[zone] = true
		zones = append(zones, zone)
	}
	return zones
}

// ValidName aceita um nome DNS com um ou mais rotulos validos.
func ValidName(name string) bool {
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
	if !ValidName(name) {
		return "", errors.New("nome inválido: use letras minúsculas, números e hífens (ex.: tomatos ou admin.drcae)")
	}
	if !ValidName(zone) || !strings.Contains(zone, ".") {
		return "", errors.New("zona da malha inválida")
	}
	fqdn := name + "." + zone
	if len(fqdn) > 253 {
		return "", errors.New("nome demasiado longo")
	}
	return fqdn, nil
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

// InZone informa se name ja esta dentro de uma das zonas (nao reexpor).
func InZone(name string, zones []string) bool {
	for _, zone := range zones {
		if name == zone || strings.HasSuffix(name, "."+zone) {
			return true
		}
	}
	return false
}

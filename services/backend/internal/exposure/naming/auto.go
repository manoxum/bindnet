package naming

import (
	"sort"
	"strings"
)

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
		return name, ValidName(name)
	}
	return "", false
}

package localtlds

import (
	"context"
	"database/sql"
	"strings"

	"bindnet/backend/internal/dns/dnsconfig"
)

// Zones devolve os sufixos tratados como locais (DNS_LOCAL_TLDS e
// local_dns_tlds) e as entradas de DOMAINS (discover mode), normalizados
// sem "*."/"." iniciais. Usado pela API de integracao para dizer se um
// dominio publicado vai resolver localmente.
func Zones(ctx context.Context, db *sql.DB) (tlds, domains []string, err error) {
	entries, err := loadLocalTLDs(ctx, db)
	if err != nil {
		return nil, nil, err
	}
	for _, entry := range entries {
		tlds = append(tlds, strings.TrimPrefix(strings.TrimPrefix(entry.TLD, "*."), "."))
	}
	cfg, err := dnsconfig.Load(ctx, db)
	if err != nil {
		return nil, nil, err
	}
	for _, raw := range strings.Split(cfg[dnsconfig.KeyDomains], ",") {
		value := strings.ToLower(strings.TrimSpace(raw))
		value = strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(value, "**."), "*."), ".")
		if value != "" {
			domains = append(domains, value)
		}
	}
	return tlds, domains, nil
}

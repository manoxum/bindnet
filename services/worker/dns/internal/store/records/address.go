// Package records le e aloca os registos DNS locais: A records explicitos,
// IPs estaticos dos TLDs e o offset persistente de loopback por hostname.
package records

import (
	"context"
	"database/sql"
	"net"
	"strings"
)

// ExplicitAddress devolve o A record da zona mais especifica que cobre o
// nome. Assim, uma entrada "empresa.local" vale tanto para a propria zona
// quanto para "app.empresa.local" e quaisquer outros subdominios. O DNS
// local e IPv4-only; entradas antigas ou invalidas sao ignoradas.
func ExplicitAddress(ctx context.Context, db *sql.DB, hostname string) (net.IP, bool, error) {
	var address sql.NullString
	err := db.QueryRowContext(ctx, `
		SELECT address::text
		FROM local_dns_records
		WHERE hostname = $1 OR $1 LIKE '%.' || hostname
		ORDER BY length(hostname) DESC
		LIMIT 1
	`, hostname).Scan(&address)
	if err == sql.ErrNoRows || !address.Valid || strings.TrimSpace(address.String) == "" {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	ip := parseIPv4(address.String)
	if ip == nil {
		return nil, false, nil
	}
	return ip.To4(), true, nil
}

// LoadLocalTLDAddresses retorna apenas os TLDs com IP estatico valido.
// O mapa e carregado no boot, junto com DNS_LOCAL_TLDS, para nao consultar
// Postgres no caminho quente de cada consulta DNS.
func LoadLocalTLDAddresses(ctx context.Context, db *sql.DB) (map[string]net.IP, error) {
	rows, err := db.QueryContext(ctx, `SELECT tld, address::text FROM local_dns_tlds WHERE address IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	addresses := map[string]net.IP{}
	for rows.Next() {
		var tld, raw string
		if err := rows.Scan(&tld, &raw); err != nil {
			return nil, err
		}
		if ip := parseIPv4(raw); ip != nil {
			addresses[strings.ToLower(strings.TrimSpace(tld))] = ip
		}
	}
	return addresses, rows.Err()
}

// parseIPv4 aceita tanto o formato normal quanto o formato textual INET
// do PostgreSQL, que representa um host como "10.234.1.69/32".
func parseIPv4(raw string) net.IP {
	raw = strings.TrimSpace(raw)
	if strings.Contains(raw, "/") {
		ip, network, err := net.ParseCIDR(raw)
		if err != nil {
			return nil
		}
		ones, bits := network.Mask.Size()
		if bits != 32 || ones != 32 {
			return nil
		}
		return ip.To4()
	}
	ip := net.ParseIP(raw)
	if ip == nil || ip.To4() == nil {
		return nil
	}
	return ip.To4()
}

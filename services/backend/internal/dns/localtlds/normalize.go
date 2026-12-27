package localtlds

import (
	"fmt"
	"net"
	"sort"
	"strings"

	"bindnet/backend/internal/dns/dnsconfig"
)

type localTLD struct {
	TLD     string `json:"tld"`
	Mode    string `json:"mode"`
	Address string `json:"address,omitempty"`
}

func normalizeLocalTLDs(entries []localTLD) ([]localTLD, error) {
	if len(entries) == 0 {
		return nil, fmt.Errorf("DNS_LOCAL_TLDS deve conter pelo menos um TLD valido")
	}
	seen := map[string]bool{}
	result := make([]localTLD, 0, len(entries))
	for _, entry := range entries {
		entry.TLD = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(entry.TLD)), ".")
		if entry.TLD == "" || seen[entry.TLD] || dnsconfig.ValidateLocalTLDs(entry.TLD) != nil {
			return nil, fmt.Errorf("TLD local invalido: %q", entry.TLD)
		}
		seen[entry.TLD] = true
		entry.Address = strings.TrimSpace(entry.Address)
		switch entry.Mode {
		case "automatic":
			entry.Address = ""
		case "static":
			ip := parseStaticIPv4(entry.Address)
			if ip == nil {
				return nil, fmt.Errorf("IP IPv4 estatico invalido para %s", entry.TLD)
			}
			entry.Address = ip.String()
		default:
			return nil, fmt.Errorf("modo invalido para %s", entry.TLD)
		}
		result = append(result, entry)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].TLD < result[j].TLD })
	return result, nil
}

// parseStaticIPv4 aceita o formato IPv4 normal e o retorno INET do
// PostgreSQL ("10.234.1.69/32"), sempre normalizando para o host IPv4.
func parseStaticIPv4(raw string) net.IP {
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

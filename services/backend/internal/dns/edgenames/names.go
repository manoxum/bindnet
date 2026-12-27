// Package edgenames le os nomes (server_name) que o nginx de borda atende.
package edgenames

import (
	"bindnet/backend/internal/platform/config"
)

const DefaultConfigPath = "/nginx-config"

// ConfigRoot e onde o backend ve a configuracao do nginx de borda.
func ConfigRoot() string {
	return config.Getenv("NGINX_CONFIG_PATH", DefaultConfigPath)
}

// Hosts devolve os server_name concretos (sem curinga) do nginx de borda.
func Hosts(root string) []string {
	hosts, _ := Names(root)
	return hosts
}

// Names separa os nomes do nginx de borda em hosts concretos e zonas curinga
// (*.zona). Um nome declarado das duas formas conta como zona.
func Names(root string) (hosts, zones []string) {
	for _, server := range Scan(root) {
		if server.Kind == "host" {
			hosts = append(hosts, server.Name)
		} else {
			zones = append(zones, server.Name)
		}
	}
	return hosts, zones
}

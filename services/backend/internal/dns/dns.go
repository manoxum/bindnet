// Package dns liga o painel ao dns-provider. As rotas da configuracao e do
// servico vivem aqui; cada tema tem o seu subpacote (dnsconfig, localtlds,
// records, peers, meshroutes, edgenames), e este ficheiro e a fachada usada
// pelos outros pacotes do backend.
package dns

import (
	"bindnet/backend/internal/audit"
	"bindnet/backend/internal/auth"
	"bindnet/backend/internal/dns/dnsconfig"
	"bindnet/backend/internal/dns/edgenames"
	"bindnet/backend/internal/dns/localtlds"
	"bindnet/backend/internal/dns/meshroutes"
	"bindnet/backend/internal/dns/peers"
	"bindnet/backend/internal/dns/records"
	"bindnet/backend/internal/workerapi"
	"context"
	"database/sql"
	"net/http"
)

// Chaves de dns_config (ver dnsconfig).
const (
	KeyLocalTLDs    = dnsconfig.KeyLocalTLDs
	KeyDomains      = dnsconfig.KeyDomains
	KeyNodeName     = dnsconfig.KeyNodeName
	KeyRemoteRoutes = dnsconfig.KeyRemoteRoutes
	KeyAutoExpose   = dnsconfig.KeyAutoExpose
	KeyVisible      = dnsconfig.KeyVisible
	KeyMeshMode     = dnsconfig.KeyMeshMode
)

// HostDNSConfig conserva as zonas do operador ao sincronizar o resolved no boot.
func HostDNSConfig(ctx context.Context, db *sql.DB) (map[string]string, error) {
	return dnsconfig.Load(ctx, db)
}

// LocalZones devolve os TLDs locais e as entradas de DOMAINS (ver localtlds.Zones).
func LocalZones(ctx context.Context, db *sql.DB) (tlds, domains []string, err error) {
	return localtlds.Zones(ctx, db)
}

// NginxConfigRoot e onde o backend ve a configuracao do nginx de borda.
func NginxConfigRoot() string { return edgenames.ConfigRoot() }

// NginxHosts devolve os server_name concretos (sem curinga) do nginx de borda.
func NginxHosts(root string) []string { return edgenames.Hosts(root) }

// NginxNames separa os nomes do nginx de borda em hosts concretos e zonas curinga.
func NginxNames(root string) (hosts, zones []string) { return edgenames.Names(root) }

// RegisterDNSPeerRoutes expoe a busca manual de Bindnets (ver peers).
func RegisterDNSPeerRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, worker *workerapi.Client, audit *audit.Client) {
	peers.RegisterRoutes(mux, admin, db, worker, audit)
}

// RegisterDNSRecordRoutes expoe os registos locais (ver records).
func RegisterDNSRecordRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, audit *audit.Client) {
	records.RegisterRoutes(mux, admin, db, audit)
}

// RegisterDNSRouteRoutes expoe as rotas da malha (ver meshroutes).
func RegisterDNSRouteRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, audit *audit.Client) {
	meshroutes.RegisterRoutes(mux, admin, db, audit)
}

// RegisterLocalTLDRoutes expoe os TLDs locais (ver localtlds).
func RegisterLocalTLDRoutes(mux *http.ServeMux, admin *auth.Administrator, db *sql.DB, audit *audit.Client) {
	localtlds.RegisterRoutes(mux, admin, db, audit)
}

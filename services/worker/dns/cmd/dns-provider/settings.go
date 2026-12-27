package main

import (
	"context"
	"database/sql"
	"log"
	"net"
	"time"

	"bindnet/dns-provider/internal/config"
	"bindnet/dns-provider/internal/nginx"
	"bindnet/dns-provider/internal/store"
	"bindnet/dns-provider/internal/store/records"
)

// loadDNSConfig le a configuracao de DNS, que vem do painel (tabela
// dns_config), nao mais do .env. O import abaixo traz uma unica vez o que
// ainda estiver no ambiente, para a instalacao existente nao cair nos
// defaults na primeira subida depois da migracao.
func loadDNSConfig(db *sql.DB) map[string]string {
	dnsCfgCtx, dnsCfgCancel := context.WithTimeout(context.Background(), 10*time.Second)
	if err := store.ImportDNSConfigFromEnv(dnsCfgCtx, db); err != nil {
		log.Printf("[dns-provider] aviso: falha ao importar dns_config do ambiente: %v", err)
	}
	dnsCfg, err := store.LoadDNSConfig(dnsCfgCtx, db)
	dnsCfgCancel()
	if err != nil {
		log.Fatalf("[dns-provider] erro ao ler dns_config do Postgres: %v", err)
	}
	return dnsCfg
}

// localZones junta tudo o que este no responde localmente.
type localZones struct {
	tlds         map[string]bool
	tldAddresses map[string]net.IP
	domains      map[string]bool
	nginxNames   nginx.Names
}

func loadLocalZones(db *sql.DB, dnsCfg map[string]string) localZones {
	tlds, err := config.ParseTLDs(store.Setting(dnsCfg, store.KeyLocalTLDs, "local.com,local,test,example"))
	if err != nil {
		log.Fatalf("[dns-provider] %v", err)
	}
	log.Printf("[dns-provider] TLDs locais resolvidos: %v", config.ZoneNames(tlds))
	tldAddressCtx, tldAddressCancel := context.WithTimeout(context.Background(), 10*time.Second)
	tldAddresses, err := records.LoadLocalTLDAddresses(tldAddressCtx, db)
	tldAddressCancel()
	if err != nil {
		log.Fatalf("[dns-provider] erro ao ler IPs estaticos dos TLDs: %v", err)
	}

	domainZones, err := config.ParseOptionalDomains(store.Setting(dnsCfg, store.KeyDomains, ""), "DOMAINS")
	if err != nil {
		log.Fatalf("[dns-provider] %v", err)
	}
	if len(domainZones) > 0 {
		log.Printf("[dns-provider] zonas declaradas em DOMAINS: %v", config.ZoneNames(domainZones))
	}
	nginxNames := nginx.LoadNames(config.Getenv("NGINX_CONFIG_PATH", "/nginx-config"))
	if len(nginxNames.Hosts) > 0 || len(nginxNames.Zones) > 0 {
		log.Printf("[dns-provider] server_name do nginx descobertos: hosts=%v zonas=%v", config.ZoneNames(nginxNames.Hosts), config.ZoneNames(nginxNames.Zones))
	}
	return localZones{tlds: tlds, tldAddresses: tldAddresses, domains: domainZones, nginxNames: nginxNames}
}

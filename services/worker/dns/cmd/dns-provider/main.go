// Comando dns-provider e um servidor DNS split-horizon: para os TLDs
// locais (DNS_LOCAL_TLDS) responde de forma diferente conforme o IP em que
// a consulta chegou (host/container/hotspot, ver internal/core.View) e
// encaminha qualquer outro dominio para DNS publico. Substitui o antigo
// wrapper baseado em CoreDNS+Corefile por um binario Go proprio, unica
// forma pratica de implementar as tres views + alocacao persistente de IP
// de loopback por hostname (Postgres, com cache Redis).
package main

import (
	"context"
	"log"
	"time"

	"bindnet/dns-provider/internal/blocklist"
	"bindnet/dns-provider/internal/cache"
	"bindnet/dns-provider/internal/config"
	"bindnet/dns-provider/internal/core"
	"bindnet/dns-provider/internal/discover"
	"bindnet/dns-provider/internal/dnsserver"
	"bindnet/dns-provider/internal/querylog"
	"bindnet/dns-provider/internal/store"
	"bindnet/dns-provider/internal/store/mesh"
)

func main() {
	log.SetFlags(log.LstdFlags)
	log.Println("[dns-provider] iniciando servidor DNS split-horizon")

	db, err := store.OpenPostgres()
	if err != nil {
		log.Fatalf("[dns-provider] erro ao conectar no Postgres: %v", err)
	}
	defer db.Close()

	dnsCfg := loadDNSConfig(db)
	local := loadLocalZones(db, dnsCfg)
	addresses := discoverListenAddresses(db)
	timeout := addressWaitTimeout()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	redisCache, err := cache.Open(ctx)
	cancel()
	if err != nil {
		log.Fatalf("[dns-provider] erro ao conectar no Redis: %v", err)
	}

	hydrateCtx, hydrateCancel := context.WithTimeout(context.Background(), 30*time.Second)
	if err := cache.Hydrate(hydrateCtx, db, redisCache); err != nil {
		log.Printf("[dns-provider] aviso: falha ao hidratar cache Redis a partir do Postgres: %v", err)
	}
	hydrateCancel()

	nodeName := store.Setting(dnsCfg, store.KeyNodeName, hostname())
	identityCtx, identityCancel := context.WithTimeout(context.Background(), 10*time.Second)
	fingerprint, err := mesh.EnsureNodeFingerprint(identityCtx, db)
	identityCancel()
	if err != nil {
		log.Fatalf("[dns-provider] erro ao garantir fingerprint local: %v", err)
	}
	remoteMode := config.NormalizeRemoteRouteMode(store.Setting(dnsCfg, store.KeyRemoteRoutes, "auto"))
	discoverPort := config.Getenv("DISCOVER_PORT", "8531")

	routes := core.NewTable()
	routesCtx, routesCancel := context.WithTimeout(context.Background(), 10*time.Second)
	if loaded, err := mesh.LoadAllRoutes(routesCtx, db); err != nil {
		log.Printf("[dns-provider] aviso: falha ao carregar tabela de descoberta do Postgres: %v", err)
	} else {
		routes.Replace(loaded)
	}
	routesCancel()

	cfg := &core.Config{
		TLDs:         local.tlds,
		TLDAddresses: local.tldAddresses,
		DomainZones:  local.domains,
		NginxHosts:   local.nginxNames.Hosts,
		NginxZones:   local.nginxNames.Zones,
		DB:           db,
		Cache:        redisCache,
		Routes:       routes,
		NodeName:     nodeName,
		Fingerprint:  fingerprint,
		RemoteMode:   remoteMode,
	}
	log.Printf("[dns-provider] no de descoberta '%s' fingerprint=%s, rotas remotas: %s", nodeName, fingerprint, remoteMode)

	// O servidor HTTP de descoberta e o poll de peers nao dependem de
	// nenhuma interface/IP de rede do host - sobem incondicionalmente,
	// assim que Postgres/Redis/fingerprint estiverem prontos, para que um
	// gateway Docker ou HOST_SOURCE_CIDR ausente/desatualizado nunca torne
	// este no invisivel para quem esta tentando descobri-lo.
	// Bloqueio de conteudo por dominio: foto em memoria alimentada por
	// poll do Postgres (planos/regras/categorias + mapa IP->plano
	// publicado pelo backend). Inofensivo enquanto nao ha planos - o
	// Blocked so age quando o IP de origem tem plano vinculado.
	blocks := blocklist.NewStore()
	go blocks.StartPoll(db, 10*time.Second)
	queries := querylog.NewRecorder()
	go queries.Start(db)

	go discover.StartServer(cfg, discoverPort, db)
	go discover.PollPeers(cfg)

	for _, gateway := range addresses.dockerGateways {
		gateway := gateway
		go serveWhenIPAvailable(gateway, "gateway Docker", timeout, queries.Wrap("container", dnsserver.NewHandler(cfg, core.ViewContainer, gateway, blocks)))
	}
	for _, hostIP := range addresses.hostSourceIPs {
		hostIP := hostIP
		go serveWhenIPAvailable(hostIP, "peer/LAN (HOST_SOURCE_CIDR)", timeout, queries.Wrap("lan", dnsserver.NewHandler(cfg, core.ViewContainer, hostIP, blocks)))
	}
	go serveWhenIPAvailable(addresses.hotspotGateway, "hotspot", timeout, queries.Wrap("hotspot", dnsserver.NewHandler(cfg, core.ViewHotspot, addresses.hotspotGateway, blocks)))

	log.Fatalf("[dns-provider] erro no servidor: %v", dnsserver.Serve("127.0.0.1:53", queries.Wrap("host", dnsserver.NewHandler(cfg, core.ViewHost, "", blocks))))
}

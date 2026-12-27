package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"strings"
	"time"

	"bindnet/dns-provider/internal/netdetect"
	"bindnet/dns-provider/internal/store"
)

// listenAddresses sao os IPs deste host em que o DNS responde, por view.
type listenAddresses struct {
	hotspotGateway string
	hostSourceIPs  []string
	dockerGateways []string
}

func discoverListenAddresses(db *sql.DB) listenAddresses {
	gatewayCtx, gatewayCancel := context.WithTimeout(context.Background(), 10*time.Second)
	hotspotGateway, err := store.LoadHotspotGateway(gatewayCtx, db, "192.168.12.1")
	gatewayCancel()
	if err != nil {
		log.Fatalf("[dns-provider] erro ao ler HOTSPOT_GATEWAY de hotspot_config: %v", err)
	}
	log.Printf("[dns-provider] gateway do hotspot carregado do banco: %s", hotspotGateway)

	hostSourceIPs, err := netdetect.DiscoverHostSourceIPs(os.Getenv("HOST_SOURCE_CIDR"), "127.0.0.1", hotspotGateway)
	if err != nil {
		log.Fatalf("[dns-provider] erro ao interpretar HOST_SOURCE_CIDR: %v", err)
	}
	if len(hostSourceIPs) > 0 {
		if strings.TrimSpace(os.Getenv("HOST_SOURCE_CIDR")) == "" {
			log.Printf("[dns-provider] IPs LAN/peer detectados automaticamente: %v", hostSourceIPs)
		} else {
			log.Printf("[dns-provider] IPs LAN/peer detectados via HOST_SOURCE_CIDR: %v", hostSourceIPs)
		}
	}

	dockerExcludes := append([]string{hotspotGateway}, hostSourceIPs...)
	dockerGateways, err := netdetect.DiscoverDockerGateways(dockerExcludes...)
	if err != nil {
		log.Fatalf("[dns-provider] erro ao descobrir gateways Docker locais: %v", err)
	}
	if len(dockerGateways) == 0 {
		log.Printf("[dns-provider] aviso: nenhum gateway Docker local detectado; a view container nao sera aberta")
	} else {
		log.Printf("[dns-provider] gateways Docker detectados para a view container: %v", dockerGateways)
	}
	return listenAddresses{hotspotGateway: hotspotGateway, hostSourceIPs: hostSourceIPs, dockerGateways: dockerGateways}
}

// addressWaitTimeout e quanto cada listener espera pelo seu IP antes de
// avisar e tentar de novo.
func addressWaitTimeout() time.Duration {
	timeout := 90 * time.Second
	if raw := os.Getenv("COREDNS_WAIT_TIMEOUT"); raw != "" {
		if seconds, err := time.ParseDuration(raw + "s"); err == nil {
			timeout = seconds
		}
	}
	return timeout
}

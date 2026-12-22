// Package core reune os tipos de dominio compartilhados pelo dns-provider
// (Config de runtime, View e a tabela de rotas) - o nucleo que os demais
// pacotes (zones, discover, dnsserver, store, cache) importam sem criar
// ciclos entre si.
package core

import (
	"database/sql"
	"net"
	"sync/atomic"

	"github.com/redis/go-redis/v9"
)

// View identifica por qual IP de bind a consulta chegou - como cada view
// e um socket UDP separado (ver cmd/dns-provider/main.go), o bind em si ja
// diz de onde a consulta veio, sem precisar inspecionar o IP remoto do
// cliente: containers so alcancam o host pelos gateways Docker detectados
// no host, peers na LAN chegam pelo IP de HOST_SOURCE_CIDR, clientes do
// hotspot so alcancam via HOTSPOT_GATEWAY, e o proprio host consulta via
// 127.0.0.1 (resolv.conf/systemd-resolved apontam pra ai).
type View int

const (
	ViewHost View = iota
	ViewContainer
	ViewHotspot
)

// Config carrega o estado de runtime do dns-provider, montado uma vez na
// inicializacao (ver cmd/dns-provider/main.go) e lido pelos handlers e
// goroutines de descoberta. Nenhum campo muda depois do boot exceto o
// conteudo de Routes, trocado atomicamente pela goroutine de poll.
type Config struct {
	TLDs map[string]bool
	// TLDAddresses fixa a resposta A para todos os nomes sob um TLD local.
	// A ausencia da chave preserva o split-horizon automatico.
	TLDAddresses map[string]net.IP
	DomainZones  map[string]bool
	NginxHosts   map[string]bool
	NginxZones   map[string]bool
	DB           *sql.DB
	Cache        *redis.Client
	Routes       *Table
	NodeName     string
	Fingerprint  string
	RemoteMode   string

	// exposed sao os nomes expostos na malha pelo backend (mesh_exposures),
	// relidos a cada ciclo de poll; lidos tambem pelo servidor HTTP de
	// descoberta, por isso atomicos.
	exposed atomic.Pointer[[]string]
	// tunnels sao as zonas remotas com tunel local ativo (mesh_tunnels).
	tunnels atomic.Pointer[map[string]bool]
	// gateway e a URL publica (Pangolin) por onde os vizinhos chegam a este
	// no quando nenhum canal direto responde (mesh_gateway); "" sem gateway.
	gateway atomic.Pointer[string]
}

// SetExposed troca a lista de nomes expostos na malha.
func (c *Config) SetExposed(names []string) {
	c.exposed.Store(&names)
}

// Exposed devolve os nomes expostos na malha (pode ser vazio).
func (c *Config) Exposed() []string {
	if names := c.exposed.Load(); names != nil {
		return *names
	}
	return nil
}

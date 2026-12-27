// Package meshtunnel liga os nomes dos Bindnets remotos a um tunel local: o
// dns-provider responde a esses nomes com um IP deste no e o nginx local
// reparte cada pedido pelos canais (IPs) do no remoto, com o TLS terminado
// com a CA deste no (o browser nao precisa de confiar na CA do outro no).
// As rotas vem de discover_routes (escrita pelo dns-provider); cada zona
// remota ganha um site bindnet-tunnel-<zona> no nginx e uma linha em
// mesh_tunnels, que o dns-provider le para comecar a responder localmente.
package meshtunnel

import (
	"context"
	"database/sql"
	"log"
	"strings"
	"sync"
	"time"

	"bindnet/backend/internal/dns"
	"bindnet/backend/internal/exposure"
	"bindnet/backend/internal/meshtunnel/tunnels"
	"bindnet/backend/internal/meshtunnel/zones"
	"bindnet/backend/internal/pairing"
	"bindnet/backend/internal/workerapi"
)

// Service mantem um site de tunel no nginx por zona remota da malha.
type Service struct {
	db         *sql.DB
	worker     *workerapi.Client
	root       string
	ensureCert func(name string, domains []string) error
	pairings   *pairing.Service
	mu         sync.Mutex
}

func NewService(db *sql.DB, worker *workerapi.Client, ensureCert func(string, []string) error) *Service {
	return &Service{db: db, worker: worker, root: dns.NginxConfigRoot(), ensureCert: ensureCert}
}

// Scope junta o que limita os nomes com tunel: DOMAINS (raizes da malha e
// zonas deste no), os TLDs locais e os nomes servidos pelo nginx local.
func (s *Service) scope(config map[string]string) zones.Scope {
	domains := strings.FieldsFunc(config[dns.KeyDomains], func(r rune) bool { return r == ',' || r == ' ' || r == '\n' })
	local := exposure.LocalTLDs(config[dns.KeyLocalTLDs])
	hosts, wildcards := dns.NginxNames(s.root)
	local = append(append(local, hosts...), wildcards...)
	return zones.New(domains, local)
}

// List devolve os tuneis ativos.
func (s *Service) List(ctx context.Context) ([]tunnels.Tunnel, error) {
	return tunnels.List(ctx, s.db)
}

// StartLoop reconcilia periodicamente; as rotas mudam a cada poll do
// dns-provider (15s).
func (s *Service) StartLoop(ctx context.Context, interval time.Duration) {
	for {
		if err := s.Reconcile(ctx); err != nil {
			log.Printf("[backend] tuneis da malha: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
		}
	}
}

package meshtunnel

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"bindnet/backend/internal/dns"
	"bindnet/backend/internal/exposure"
	"bindnet/backend/internal/meshmode"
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

// scope junta o que limita os nomes com tunel: DOMAINS (raizes da malha e
// zonas deste no), os TLDs locais e os nomes servidos pelo nginx local.
func (s *Service) scope(config map[string]string) scope {
	domains := strings.FieldsFunc(config[dns.KeyDomains], func(r rune) bool { return r == ',' || r == ' ' || r == '\n' })
	local := exposure.LocalTLDs(config[dns.KeyLocalTLDs])
	hosts, zones := dns.NginxNames(s.root)
	local = append(append(local, hosts...), zones...)
	return meshScope(domains, local)
}

// Reconcile cria, atualiza e remove os sites de tunel conforme as rotas da
// malha e ativa o nginx (nginx -t antes) quando algo mudou. mesh_tunnels so
// e escrita depois do reload: o dns-provider so passa a responder com IP
// local quando o nginx ja atende a zona.
func (s *Service) Reconcile(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	config, err := dns.HostDNSConfig(ctx, s.db)
	if err != nil {
		return err
	}
	routes, err := loadRemoteRoutes(ctx, s.db)
	if err != nil {
		return err
	}
	if !meshmode.Parse(config[meshmode.Key]).CanReceive() {
		// Malha sem receber: nenhum servico remoto tem tunel (os que havia
		// saem do nginx e do DNS neste ciclo).
		routes = nil
	}
	existing, err := listTunnels(ctx, s.db)
	if err != nil {
		return err
	}
	paired, err := s.withPairings(ctx, desiredTunnels(routes, s.scope(config)), routes)
	if err != nil {
		return err
	}
	desired := map[string]Tunnel{}
	for _, tunnel := range paired {
		desired[tunnel.Domain] = tunnel
	}
	current := map[string]Tunnel{}
	var removed []string
	for _, tunnel := range existing {
		current[tunnel.Domain] = tunnel
		if _, keep := desired[tunnel.Domain]; keep {
			continue
		}
		// Sai do DNS antes de sair do nginx: os nomes voltam a ser
		// encaminhados pela malha.
		if err := deleteTunnel(ctx, s.db, tunnel.Domain); err != nil {
			return err
		}
		if err := removeSite(s.root, tunnel.Domain); err != nil {
			return err
		}
		removed = append(removed, tunnel.Domain)
	}
	var written []Tunnel
	for _, tunnel := range desired {
		site := render(tunnel)
		if _, ok := current[tunnel.Domain]; ok && siteContent(s.root, tunnel.Domain) == site {
			continue
		}
		if err := s.ensureCert(certificateName(tunnel), certificateDomains(tunnel)); err != nil {
			log.Printf("[backend] tunel de %s ignorado: falha ao emitir o certificado: %v", tunnel.Domain, err)
			continue
		}
		if err := writeSite(s.root, tunnel.Domain, site); err != nil {
			return err
		}
		written = append(written, tunnel)
	}
	gatewayChanged, gatewayWritten, err := s.syncGateway(ctx, config)
	if err != nil {
		log.Printf("[backend] gateway da malha: %v", err)
	}
	directChanged, err := s.syncDirect(ctx)
	if err != nil {
		log.Printf("[backend] canal direto da malha: %v", err)
	}
	if len(written) == 0 && len(removed) == 0 && !gatewayChanged && !directChanged {
		return nil
	}
	if err := s.worker.Call(ctx, http.MethodPost, "/edge/activate", config, nil); err != nil {
		// Nao deixa um site invalido em sites-enabled; os que ja existiam
		// voltam no proximo ciclo.
		for _, tunnel := range written {
			_ = removeSite(s.root, tunnel.Domain)
			_ = deleteTunnel(ctx, s.db, tunnel.Domain)
		}
		if gatewayWritten {
			_ = removeNamedSite(s.root, gatewaySiteName)
		}
		if directChanged {
			_ = removeNamedSite(s.root, directSiteName)
		}
		return fmt.Errorf("falha ao ativar os tuneis no nginx: %w", err)
	}
	for _, tunnel := range written {
		if err := upsertTunnel(ctx, s.db, tunnel); err != nil {
			return err
		}
	}
	log.Printf("[backend] tuneis da malha: %d escrito(s), %d removido(s); gateway alterado: %v", len(written), len(removed), gatewayChanged)
	return nil
}

// List devolve os tuneis ativos.
func (s *Service) List(ctx context.Context) ([]Tunnel, error) {
	return listTunnels(ctx, s.db)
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

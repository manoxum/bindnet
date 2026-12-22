package exposure

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"bindnet/backend/internal/dns"
	"bindnet/backend/internal/workerapi"
)

// ErrConflict e ErrInvalid separam os erros do operador (409/400) das
// falhas internas.
var (
	ErrConflict = errors.New("conflito")
	ErrInvalid  = errors.New("pedido inválido")
)

// Service cria e remove exposicoes: certificado da CA local, site nginx,
// registro no Postgres e reload validado do nginx (nginx -t antes).
type Service struct {
	db         *sql.DB
	worker     *workerapi.Client
	root       string
	ensureCert func(name string, domains []string) error
	mu         sync.Mutex
}

func NewService(db *sql.DB, worker *workerapi.Client, ensureCert func(string, []string) error) *Service {
	return &Service{db: db, worker: worker, root: dns.NginxConfigRoot(), ensureCert: ensureCert}
}

func (s *Service) config(ctx context.Context) (map[string]string, []string, error) {
	config, err := dns.HostDNSConfig(ctx, s.db)
	if err != nil {
		return nil, nil, err
	}
	return config, MeshZones(config[dns.KeyDomains]), nil
}

func (s *Service) activate(ctx context.Context, config map[string]string) error {
	return s.worker.Call(ctx, http.MethodPost, "/edge/activate", config, nil)
}

// isExposureName informa se o nome e servido por um site de exposicao.
func isExposureName(root, name string) bool {
	_, err := os.Stat(filepath.Join(root, "sites-available", siteFileName(name)))
	return err == nil
}

// serviceKind diz se service e um site local do nginx-ui e se e uma zona
// curinga (*.service), que se expoe como *.fqdn.
func serviceKind(root, service string) (wildcard bool, ok bool) {
	hosts, zones := dns.NginxNames(root)
	for _, zone := range zones {
		if zone == service {
			return true, true
		}
	}
	for _, host := range hosts {
		if host == service {
			return false, true
		}
	}
	return false, false
}

// prepare valida um pedido e grava o certificado e o site, sem ativar.
// Devolve se a exposicao e de zona (curinga).
func (s *Service) prepare(ctx context.Context, service, fqdn string, zones []string, taken map[string]bool) (bool, error) {
	wildcard, ok := serviceKind(s.root, service)
	if !ok {
		return false, fmt.Errorf("%w: %s não é um serviço local do nginx-ui", ErrInvalid, service)
	}
	if isExposureName(s.root, service) {
		return false, fmt.Errorf("%w: %s já é uma exposição na malha", ErrInvalid, service)
	}
	if inZone(service, zones) {
		return false, fmt.Errorf("%w: %s já está na zona da malha", ErrInvalid, service)
	}
	if taken[fqdn] {
		return false, fmt.Errorf("%w: %s já está exposto", ErrConflict, fqdn)
	}
	if used, _, err := siteInfo(s.root, fqdn, wildcard); err != nil {
		return false, err
	} else if used {
		return false, fmt.Errorf("%w: %s já é atendido por outro site do nginx", ErrConflict, fqdn)
	}
	active, originTLS, err := siteInfo(s.root, service, wildcard)
	if err != nil {
		return false, err
	}
	if !active {
		return false, fmt.Errorf("%w: %s não está ativo no nginx (sites-enabled)", ErrInvalid, service)
	}
	domains := []string{fqdn}
	if wildcard {
		domains = append(domains, "*."+fqdn)
	}
	if err := s.ensureCert(fqdn, domains); err != nil {
		return false, fmt.Errorf("falha ao emitir o certificado de %s: %w", fqdn, err)
	}
	return wildcard, writeSite(s.root, fqdn, render(fqdn, service, originTLS, wildcard))
}

func takenNames(items []Exposure) map[string]bool {
	taken := map[string]bool{}
	for _, item := range items {
		taken[item.FQDN] = true
	}
	return taken
}

// Create expoe service como name.zone (zone vazia: a primeira da malha).
func (s *Service) Create(ctx context.Context, service, name, zone string) (Exposure, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	config, zones, err := s.config(ctx)
	if err != nil {
		return Exposure{}, err
	}
	if len(zones) == 0 {
		return Exposure{}, fmt.Errorf("%w: defina a zona da malha em DNS (DOMAINS, ex.: xcosta.bnet.com)", ErrInvalid)
	}
	if zone == "" {
		zone = zones[0]
	}
	if !inZone(zone, zones) {
		return Exposure{}, fmt.Errorf("%w: %s não é uma zona da malha deste nó", ErrInvalid, zone)
	}
	fqdn, err := BuildFQDN(name, zone)
	if err != nil {
		return Exposure{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	existing, err := listExposures(ctx, s.db)
	if err != nil {
		return Exposure{}, err
	}
	wildcard, err := s.prepare(ctx, service, fqdn, zones, takenNames(existing))
	if err != nil {
		_ = removeSite(s.root, fqdn)
		return Exposure{}, err
	}
	item := Exposure{FQDN: fqdn, Service: service, Source: SourceManual, Wildcard: wildcard}
	if err := insertExposure(ctx, s.db, item); err != nil {
		_ = removeSite(s.root, fqdn)
		return Exposure{}, err
	}
	if err := s.activate(ctx, config); err != nil {
		// nginx -t falhou ou o reload nao correu: desfaz para nao deixar um
		// site invalido em sites-enabled (derrubaria o nginx no proximo arranque).
		_ = removeSite(s.root, fqdn)
		_ = deleteExposure(ctx, s.db, fqdn)
		return Exposure{}, fmt.Errorf("o nginx recusou a exposição: %w", err)
	}
	log.Printf("[backend] servico %s exposto na malha como %s", service, fqdn)
	item.CreatedAt = time.Now().Format(time.RFC3339)
	return item, nil
}

// Remove apaga a exposicao e recarrega o nginx.
func (s *Service) Remove(ctx context.Context, fqdn string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	config, _, err := s.config(ctx)
	if err != nil {
		return err
	}
	if err := removeSite(s.root, fqdn); err != nil {
		return err
	}
	if err := deleteExposure(ctx, s.db, fqdn); err != nil {
		return err
	}
	log.Printf("[backend] exposicao %s removida da malha", fqdn)
	return s.activate(ctx, config)
}

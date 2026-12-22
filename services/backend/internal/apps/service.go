package apps

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"bindnet/backend/internal/nginxsites"
	"bindnet/backend/internal/workerapi"
)

// AdminURL e o endereco do painel/API do Bindnet entregue as aplicacoes.
const AdminURL = "https://admin.bindnet.local.com"

// edgeAddress e o nginx de borda na rede "proxy" (servico Compose).
const edgeAddress = "nginx:443"

var (
	ErrInvalid  = errors.New("pedido inválido")
	ErrNotFound = errors.New("aplicação não encontrada")
	ErrConflict = errors.New("conflito")
)

// Scanned e o que o worker devolve de GET /edge/apps.
type Scanned struct {
	App       string `json:"app"`
	Container string `json:"container"`
	Project   string `json:"project"`
	Service   string `json:"service"`
	Port      string `json:"port"`
	Pair      string `json:"pair"`
	Subdomain string `json:"subdomain"`
	Running   bool   `json:"running"`
	Image     string `json:"image"`
}

// Status de uma aplicacao do catalogo no painel.
const (
	StatusNotInstalled = "not_installed" // sem deploy na wnet
	StatusAvailable    = "available"     // deploy encontrado, sem integracao
	StatusIntegrated   = "integrated"
	StatusPairFailed   = "pair_failed" // dominio criado, entrega do token falhou
)

// View e a linha mostrada no separador Aplicacoes.
type View struct {
	CatalogEntry
	Status    string `json:"status"`
	Container string `json:"container,omitempty"`
	Project   string `json:"project,omitempty"`
	Running   bool   `json:"running"`
	Domain    string `json:"domain,omitempty"`
	URL       string `json:"url,omitempty"`
	LastError string `json:"lastError,omitempty"`
	// ReplacedSites sao os sites manuais desativados por esta integracao.
	ReplacedSites []string   `json:"replacedSites,omitempty"`
	IntegratedAt  *time.Time `json:"integratedAt,omitempty"`
}

type record struct {
	AppID, Container, Domain, TokenID, Status, LastError string
	// ReplacedSites sao os sites do nginx desativados para dar lugar ao
	// site da aplicacao; voltam a ser ativados quando a integracao sai.
	ReplacedSites []string
	UpdatedAt     time.Time
}

// Service junta worker (varrimento), nginx (site), CA (certificado e
// confianca no emparelhamento) e tokens de integracao.
type Service struct {
	db         *sql.DB
	worker     *workerapi.Client
	sites      *nginxsites.Manager
	ensureCert func(name string, domains []string) error
	caPEM      string
	issueToken func(ctx context.Context, name string) (id, token string, err error)
	revoke     func(ctx context.Context, id string) error
	client     *http.Client
	mu         sync.Mutex
}

type Options struct {
	DB         *sql.DB
	Worker     *workerapi.Client
	Sites      *nginxsites.Manager
	EnsureCert func(name string, domains []string) error
	CAPEM      string
	IssueToken func(ctx context.Context, name string) (id, token string, err error)
	Revoke     func(ctx context.Context, id string) error
}

func NewService(o Options) *Service {
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM([]byte(o.CAPEM))
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	transport := &http.Transport{
		// O dominio novo e servido pelo nginx de borda; o backend chega a
		// ele pela rede "proxy" sem depender do DNS do host.
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, network, edgeAddress)
		},
		TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12},
	}
	return &Service{
		db: o.DB, worker: o.Worker, sites: o.Sites, ensureCert: o.EnsureCert, caPEM: o.CAPEM,
		issueToken: o.IssueToken, revoke: o.Revoke,
		client: &http.Client{Timeout: 30 * time.Second, Transport: transport,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}
}

func (s *Service) scan(ctx context.Context) ([]Scanned, error) {
	var scanned []Scanned
	err := s.worker.Call(ctx, http.MethodGet, "/edge/apps", nil, &scanned)
	return scanned, err
}

// pickInstance escolhe o container de uma aplicacao (o em execucao primeiro).
func pickInstance(scanned []Scanned, appID string) (Scanned, bool) {
	var found *Scanned
	for i := range scanned {
		if scanned[i].App != appID {
			continue
		}
		if found == nil || (!found.Running && scanned[i].Running) {
			found = &scanned[i]
		}
	}
	if found == nil {
		return Scanned{}, false
	}
	return *found, true
}

// List cruza catalogo, varrimento e integracoes gravadas.
func (s *Service) List(ctx context.Context) ([]View, error) {
	scanned, err := s.scan(ctx)
	if err != nil {
		return nil, fmt.Errorf("varrimento das aplicações: %w", err)
	}
	records, err := s.records(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]View, 0, len(Catalog))
	for _, entry := range Catalog {
		view := View{CatalogEntry: entry, Status: StatusNotInstalled}
		if instance, ok := pickInstance(scanned, entry.ID); ok {
			view.Status = StatusAvailable
			view.Container, view.Project, view.Running = instance.Container, instance.Project, instance.Running
		}
		if r, ok := records[entry.ID]; ok {
			view.Status = r.Status
			view.Domain = r.Domain
			view.URL = "https://" + r.Domain
			view.LastError = r.LastError
			view.ReplacedSites = r.ReplacedSites
			updated := r.UpdatedAt
			view.IntegratedAt = &updated
			if view.Container == "" {
				view.Container = r.Container
			}
		}
		views = append(views, view)
	}
	return views, nil
}

// Package apps e a integracao automatica de aplicacoes compativeis com o
// Bindnet (Integracoes -> Aplicacoes). O worker varre a rede wnet pelos
// containers com as etiquetas io.bindnet.app*; para cada aplicacao do
// catalogo com deploy e sem integracao o painel oferece "Integrar", que:
//  1. reserva <subdominio>.<zona local> (padrao local.com) e emite o
//     certificado da CA local;
//  2. cria o site no nginx de borda a apontar para o container (wnet);
//  3. se a aplicacao consome a API do Bindnet (etiqueta io.bindnet.app.pair),
//     emite um token de integracao sem expiracao (revogavel) e entrega-o a
//     aplicacao pelo seu endpoint de emparelhamento, ja pelo dominio novo.
package apps

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"errors"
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

// Status de uma aplicacao do catalogo no painel.
const (
	StatusNotInstalled = "not_installed" // sem deploy na wnet
	StatusAvailable    = "available"     // deploy encontrado, sem integracao
	StatusIntegrated   = "integrated"
	StatusPairFailed   = "pair_failed" // dominio criado, entrega do token falhou
)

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

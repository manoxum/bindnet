package apps

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"bindnet/backend/internal/dns"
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
	Status       string     `json:"status"`
	Container    string     `json:"container,omitempty"`
	Project      string     `json:"project,omitempty"`
	Running      bool       `json:"running"`
	Domain       string     `json:"domain,omitempty"`
	URL          string     `json:"url,omitempty"`
	LastError    string     `json:"lastError,omitempty"`
	IntegratedAt *time.Time `json:"integratedAt,omitempty"`
}

type record struct {
	AppID, Container, Domain, TokenID, Status, LastError string
	UpdatedAt                                            time.Time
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

func (s *Service) records(ctx context.Context) (map[string]record, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT app_id,container,domain,token_id,status,last_error,updated_at FROM app_integrations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]record{}
	for rows.Next() {
		var r record
		if err := rows.Scan(&r.AppID, &r.Container, &r.Domain, &r.TokenID, &r.Status, &r.LastError, &r.UpdatedAt); err != nil {
			return nil, err
		}
		result[r.AppID] = r
	}
	return result, rows.Err()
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

// primaryZone escolhe a zona local dos dominios das aplicacoes: local.com
// quando configurada (padrao), senao o primeiro TLD local com ponto, senao
// o primeiro TLD.
func (s *Service) primaryZone(ctx context.Context) (string, error) {
	config, err := dns.HostDNSConfig(ctx, s.db)
	if err != nil {
		return "", err
	}
	return pickZone(config[dns.KeyLocalTLDs]), nil
}

func pickZone(raw string) string {
	var first, dotted string
	for _, part := range strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == ';' || r == ' ' }) {
		zone := strings.Trim(strings.TrimLeft(strings.ToLower(strings.TrimSpace(part)), "*."), ".")
		if zone == "" {
			continue
		}
		if zone == "local.com" {
			return zone
		}
		if first == "" {
			first = zone
		}
		if dotted == "" && strings.Contains(zone, ".") {
			dotted = zone
		}
	}
	switch {
	case dotted != "":
		return dotted
	case first != "":
		return first
	}
	return "local.com"
}

// siteContent gera o site da aplicacao; marker identifica-o como nosso.
func siteContent(appID, domain, container, port string) string {
	return fmt.Sprintf(`%s %s
# Gerado pelo Bindnet (Integracoes -> Aplicacoes). Editar pelo painel
# Nginx desliga a regeneracao automatica so se a primeira linha mudar.
server {
    listen 80;
    listen [::]:80;
    server_name %s;
    return 308 https://$host$request_uri;
}

server {
    listen 443 ssl;
    listen [::]:443 ssl;
    server_name %s;
    ssl_certificate /etc/nginx/ssl/%s/server.crt;
    ssl_certificate_key /etc/nginx/ssl/%s/server.key;
    ssl_protocols TLSv1.2 TLSv1.3;

    # Resolve o container a cada pedido: um container recriado (IP novo)
    # ou parado so faz este site responder 502.
    resolver 127.0.0.11 valid=10s ipv6=off;
    resolver_timeout 5s;
    set $app_upstream http://%s:%s;

    client_max_body_size 0;
    proxy_request_buffering off;

    location / {
        proxy_pass $app_upstream;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto https;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
        proxy_read_timeout 3600s;
        proxy_send_timeout 3600s;
        proxy_buffering off;
    }
}
`, nginxsites.AppMarkerPrefix, appID, domain, domain, domain, domain, container, port)
}

// domainTaken diz se outro site (que nao o desta aplicacao) ja serve o nome.
func (s *Service) domainTaken(domain, appID string) (bool, error) {
	sites, err := s.sites.List()
	if err != nil {
		return false, err
	}
	for _, site := range sites {
		if !site.Enabled || site.ManagedBy == "app:"+appID {
			continue
		}
		for _, name := range site.ServerNames {
			if strings.EqualFold(name, domain) {
				return true, nil
			}
		}
	}
	return false, nil
}

func (s *Service) save(ctx context.Context, r record) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO app_integrations (app_id,container,domain,token_id,status,last_error,updated_at)
VALUES ($1,$2,$3,$4,$5,$6,CURRENT_TIMESTAMP)
ON CONFLICT (app_id) DO UPDATE SET container=EXCLUDED.container, domain=EXCLUDED.domain, token_id=EXCLUDED.token_id,
 status=EXCLUDED.status, last_error=EXCLUDED.last_error, updated_at=CURRENT_TIMESTAMP`,
		r.AppID, r.Container, r.Domain, r.TokenID, r.Status, r.LastError)
	return err
}

// Integrate executa a integracao completa (idempotente: repetir refaz o
// site, renova o token e volta a entregá-lo).
func (s *Service) Integrate(ctx context.Context, appID string) (View, error) {
	entry, ok := catalogEntry(appID)
	if !ok {
		return View{}, ErrNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	scanned, err := s.scan(ctx)
	if err != nil {
		return View{}, fmt.Errorf("varrimento das aplicações: %w", err)
	}
	instance, ok := pickInstance(scanned, appID)
	if !ok {
		return View{}, fmt.Errorf("%w: %s não tem deploy ligado à rede wnet", ErrInvalid, entry.Name)
	}
	if !instance.Running {
		return View{}, fmt.Errorf("%w: o container %s está parado", ErrInvalid, instance.Container)
	}
	zone, err := s.primaryZone(ctx)
	if err != nil {
		return View{}, err
	}
	subdomain := instance.Subdomain
	if subdomain == "" {
		subdomain = entry.Subdomain
	}
	domain := subdomain + "." + zone
	if taken, err := s.domainTaken(domain, appID); err != nil {
		return View{}, err
	} else if taken {
		return View{}, fmt.Errorf("%w: %s já é servido por outro site do nginx", ErrConflict, domain)
	}

	if err := s.ensureCert(domain, []string{domain}); err != nil {
		return View{}, fmt.Errorf("certificado de %s: %w", domain, err)
	}
	if err := s.sites.Save(ctx, domain, siteContent(appID, domain, instance.Container, instance.Port), true); err != nil {
		return View{}, fmt.Errorf("site de %s: %w", domain, err)
	}
	log.Printf("[backend] aplicação %s publicada em https://%s -> %s:%s", appID, domain, instance.Container, instance.Port)

	records, _ := s.records(ctx)
	previous := records[appID]
	r := record{AppID: appID, Container: instance.Container, Domain: domain, TokenID: previous.TokenID, Status: StatusIntegrated}
	if entry.UsesToken && instance.Pair != "" {
		tokenID, token, err := s.issueToken(ctx, entry.Name+" (integração automática)")
		if err != nil {
			return View{}, fmt.Errorf("token de integração: %w", err)
		}
		if err := s.pair(ctx, domain, instance.Pair, token); err != nil {
			_ = s.revoke(ctx, tokenID)
			r.Status, r.LastError = StatusPairFailed, err.Error()
			log.Printf("[backend] entrega do token a %s falhou: %v", appID, err)
		} else {
			if previous.TokenID != "" && previous.TokenID != tokenID {
				_ = s.revoke(ctx, previous.TokenID)
			}
			r.TokenID = tokenID
		}
	}
	if err := s.save(ctx, r); err != nil {
		return View{}, err
	}
	views, err := s.List(ctx)
	if err != nil {
		return View{}, err
	}
	for _, view := range views {
		if view.ID == appID {
			return view, nil
		}
	}
	return View{}, ErrNotFound
}

// pair entrega o token a aplicacao pelo dominio novo (valida o site
// inteiro: DNS do nginx, certificado da CA e proxy ate ao container).
func (s *Service) pair(ctx context.Context, domain, path, token string) error {
	body, _ := json.Marshal(map[string]string{"url": AdminURL, "token": token, "caPem": s.caPEM, "domain": domain})
	var lastErr error
	// O nginx acabou de recarregar e a aplicacao pode ainda estar a subir.
	for attempt := 0; attempt < 5; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt) * 2 * time.Second):
			}
		}
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://"+domain+path, bytes.NewReader(body))
		if err != nil {
			return err
		}
		request.Header.Set("Content-Type", "application/json")
		response, err := s.client.Do(request)
		if err != nil {
			lastErr = err
			continue
		}
		message, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		response.Body.Close()
		if response.StatusCode < 300 {
			return nil
		}
		lastErr = fmt.Errorf("%s respondeu %d: %s", domain, response.StatusCode, strings.TrimSpace(string(message)))
		if response.StatusCode < 500 && response.StatusCode != http.StatusTooManyRequests {
			return lastErr
		}
	}
	return lastErr
}

// Remove desfaz a integracao: desativa e apaga o site e revoga o token.
func (s *Service) Remove(ctx context.Context, appID string) error {
	if _, ok := catalogEntry(appID); !ok {
		return ErrNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	records, err := s.records(ctx)
	if err != nil {
		return err
	}
	r, ok := records[appID]
	if !ok {
		return ErrNotFound
	}
	if content, err := s.sites.Read(r.Domain); err == nil && strings.HasPrefix(content, nginxsites.AppMarkerPrefix+" "+appID) {
		if err := s.sites.SetEnabled(ctx, r.Domain, false); err != nil && !errors.Is(err, nginxsites.ErrNotFound) {
			return err
		}
		if err := s.sites.Delete(ctx, r.Domain); err != nil && !errors.Is(err, nginxsites.ErrNotFound) {
			return err
		}
	}
	if r.TokenID != "" {
		if err := s.revoke(ctx, r.TokenID); err != nil {
			return err
		}
	}
	_, err = s.db.ExecContext(ctx, `DELETE FROM app_integrations WHERE app_id=$1`, appID)
	return err
}

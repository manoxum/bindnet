// Package publishing publica e remove os sites das integracoes no nginx de borda:
// conflitos, certificado, adocao dos sites antigos do KaxaFirme e renovacao.
package publishing

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"syscall"

	"bindnet/backend/internal/integrationsites/registry"
	"bindnet/backend/internal/integrationsites/sitespec"
	"bindnet/backend/internal/nginxsites"
)

// Edge e o que o servico usa do nginxsites.Manager (o mesmo da pagina
// Nginx: um so mutex para todas as escritas do backend).
type Edge interface {
	List() ([]nginxsites.Site, error)
	Read(name string) (string, error)
	Save(ctx context.Context, name, content string, enable bool) error
	SetEnabled(ctx context.Context, name string, enabled bool) error
	Delete(ctx context.Context, name string) error
	Reload(ctx context.Context) error
}

// Certificates emite/renova/remove os certificados dos sites.
type Certificates interface {
	Ensure(ctx context.Context, name string, domains []string) (certPath, keyPath string, renewed bool, err error)
	Remove(ctx context.Context, name string) error
}

type Service struct {
	DB    *sql.DB
	Edge  Edge
	certs Certificates
	root  string // raiz do volume nginx_config no backend (/nginx-config)
}

func NewService(db *sql.DB, edge Edge, certs Certificates, root string) *Service {
	return &Service{DB: db, Edge: edge, certs: certs, root: root}
}

// lock serializa com versoes antigas do KaxaFirme que ainda escrevem no
// nginx por docker exec (usam o mesmo ficheiro de lock com flock).
func (s *Service) lock() func() {
	f, err := os.OpenFile(filepath.Join(s.root, ".kxf-publication.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return func() {}
	}
	_ = syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
	return func() { _ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN); f.Close() }
}

// tokenActive diz se o token dono de um site ainda vale (um token
// revogado deixa o site a quem voltar a emparelhar a aplicacao).
func (s *Service) tokenActive(ctx context.Context, id string) bool {
	var n int
	_ = s.DB.QueryRowContext(ctx, `SELECT count(*) FROM integration_tokens WHERE id::text = $1 AND revoked_at IS NULL AND expires_at > CURRENT_TIMESTAMP`, id).Scan(&n)
	return n > 0
}

// Save cria ou atualiza o site da publicacao spec.Ref. replace sao os sites
// que o utilizador confirmou desativar por servirem os mesmos dominios.
func (s *Service) Save(ctx context.Context, tokenID string, spec sitespec.Spec, replace []string) (*registry.Site, error) {
	if err := spec.Validate(); err != nil {
		return nil, err
	}
	name := sitespec.SiteName(spec.Ref)
	unlock := s.lock()
	defer unlock()
	current, err := registry.Load(ctx, s.DB, name)
	if err != nil {
		return nil, err
	}
	if current != nil && current.TokenID != tokenID && s.tokenActive(ctx, current.TokenID) {
		return nil, ErrNotOwner
	}
	if current == nil {
		if _, err := s.Edge.Read(name); err == nil {
			return nil, fmt.Errorf("%w: já existe um site %s que não foi criado pela integração", ErrConflict, name)
		}
	}
	legacy, err := s.findLegacy(spec.Ref)
	if err != nil {
		return nil, err
	}
	replaced, err := s.sitesToReplace(ctx, tokenID, name, legacy, spec.Domains, replace)
	if err != nil {
		return nil, err
	}
	certPath, keyPath := "", ""
	certName := ""
	if spec.SSL == "bindnet" {
		var certDomains []string
		certName, certDomains = sitespec.CertificateFor(spec, name)
		if certPath, keyPath, _, err = s.certs.Ensure(ctx, certName, certDomains); err != nil {
			return nil, fmt.Errorf("falha ao emitir o certificado: %w", err)
		}
	}
	if err := nginxsites.DisableSites(ctx, s.Edge, replaced); err != nil {
		return nil, fmt.Errorf("o nginx recusou a substituição: %w", err)
	}
	// Desliga os sites antigos (escritos pelo KaxaFirme por docker exec)
	// antes de ativar o novo, para o nginx nao ver server_name duplicado.
	for _, old := range legacy {
		_ = s.Edge.SetEnabled(ctx, old.name, false)
	}
	if err := s.Edge.Save(ctx, name, sitespec.Render(spec, name, certPath, keyPath), true); err != nil {
		for _, old := range legacy {
			_ = s.Edge.SetEnabled(ctx, old.name, true)
		}
		_ = nginxsites.EnableSites(ctx, s.Edge, replaced)
		return nil, fmt.Errorf("o nginx recusou o site: %w", err)
	}
	for _, old := range legacy {
		_ = s.Edge.Delete(ctx, old.name)
		log.Printf("[backend] site %s do KaxaFirme adotado pelo Bindnet como %s", old.name, name)
	}
	site := registry.Site{Name: name, Ref: spec.Ref, TokenID: tokenID, Domains: spec.Domains, SSL: spec.SSL, Spec: spec, CertName: certName, Replaced: replaced}
	if err := registry.Save(ctx, s.DB, site); err != nil {
		return nil, err
	}
	if current != nil && current.CertName != "" && current.CertName != certName {
		s.releaseCertificate(ctx, current.CertName)
	}
	s.sweepLegacyCertificates()
	return &site, nil
}

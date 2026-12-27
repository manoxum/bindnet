// Package nginxsites e a gestao basica do nginx de borda que substituiu o
// nginx-ui: lista, le, edita, ativa/desativa e remove sites em
// sites-available/sites-enabled (volume nginx_config, montado em
// /nginx-config no backend) e valida/recarrega pelo worker. Toda escrita
// passa por "nginx -t" e volta ao estado anterior se o nginx recusar.
package nginxsites

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"bindnet/backend/internal/dns"
	"bindnet/backend/internal/workerapi"
)

var (
	ErrInvalid  = errors.New("pedido inválido")
	ErrNotFound = errors.New("site não encontrado")
	ErrConflict = errors.New("conflito")
)

var siteName = regexp.MustCompile(`^[A-Za-z0-9@_][A-Za-z0-9@._-]{0,127}$`)

// Check e o resultado do "nginx -t" no container de borda.
type Check struct {
	Running bool   `json:"running"`
	Valid   bool   `json:"valid"`
	Output  string `json:"output"`
}

type Manager struct {
	root   string
	db     *sql.DB
	worker *workerapi.Client
	// mu serializa toda escrita na arvore do nginx feita pelo backend.
	mu       sync.Mutex
	activate func(context.Context) error
}

func NewManager(db *sql.DB, worker *workerapi.Client) *Manager {
	m := &Manager{root: dns.NginxConfigRoot(), db: db, worker: worker}
	m.activate = func(ctx context.Context) error {
		config, err := dns.HostDNSConfig(ctx, m.db)
		if err != nil {
			return err
		}
		return m.worker.Call(ctx, http.MethodPost, "/edge/activate", config, nil)
	}
	return m
}

func validName(name string) bool {
	return siteName.MatchString(name) && name != "." && name != ".." && !strings.Contains(name, "..")
}

func (m *Manager) availablePath(name string) string {
	return filepath.Join(m.root, "sites-available", name)
}

func (m *Manager) enabledPath(name string) string {
	return filepath.Join(m.root, "sites-enabled", name)
}

// Check executa "nginx -t" no container de borda.
func (m *Manager) Check(ctx context.Context) (Check, error) {
	var result Check
	err := m.worker.Call(ctx, http.MethodGet, "/edge/check", nil, &result)
	return result, err
}

// Reload valida e recarrega o nginx.
func (m *Manager) Reload(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.activate(ctx)
}

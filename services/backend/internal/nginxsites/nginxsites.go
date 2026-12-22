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
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"bindnet/backend/internal/dns"
	"bindnet/backend/internal/nginxconf"
	"bindnet/backend/internal/workerapi"
)

var (
	ErrInvalid  = errors.New("pedido inválido")
	ErrNotFound = errors.New("site não encontrado")
	ErrConflict = errors.New("conflito")
)

// MaxSiteSize limita o tamanho de um site editado pelo painel.
const MaxSiteSize = 256 << 10

var siteName = regexp.MustCompile(`^[A-Za-z0-9@_][A-Za-z0-9@._-]{0,127}$`)
var serverNames = regexp.MustCompile(`(?m)^[^#\n]*\bserver_name\s+([^;]+);`)

// Site resume um arquivo de sites-available.
type Site struct {
	Name        string   `json:"name"`
	Enabled     bool     `json:"enabled"`
	ServerNames []string `json:"serverNames"`
	ManagedBy   string   `json:"managedBy"`
	Size        int64    `json:"size"`
}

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

// managedBy identifica quem gerou o site pela primeira linha.
func managedBy(content string) string {
	first := strings.TrimSpace(strings.SplitN(content, "\n", 2)[0])
	switch {
	case strings.HasPrefix(first, "# kaxafirme-publication:"):
		return "kaxafirme"
	case strings.HasPrefix(first, AppMarkerPrefix):
		return "app:" + strings.TrimSpace(strings.TrimPrefix(first, AppMarkerPrefix))
	case strings.HasPrefix(first, "# Gerado pelo Bindnet"):
		return "bindnet"
	}
	return ""
}

func parseServerNames(content string) []string {
	var names []string
	for _, match := range serverNames.FindAllStringSubmatch(content, -1) {
		for _, name := range strings.Fields(match[1]) {
			names = append(names, strings.Trim(name, "\"'"))
		}
	}
	return names
}

// List devolve os sites de sites-available, mais os links de
// sites-enabled sem arquivo correspondente (marcados como ativos).
func (m *Manager) List() ([]Site, error) {
	entries, err := os.ReadDir(filepath.Join(m.root, "sites-available"))
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	sites := []Site{}
	for _, entry := range entries {
		if entry.IsDir() || !validName(entry.Name()) {
			continue
		}
		content, err := nginxconf.ReadSite(m.root, m.availablePath(entry.Name()))
		if err != nil {
			continue
		}
		_, linkErr := os.Lstat(m.enabledPath(entry.Name()))
		sites = append(sites, Site{
			Name:        entry.Name(),
			Enabled:     linkErr == nil,
			ServerNames: parseServerNames(string(content)),
			ManagedBy:   managedBy(string(content)),
			Size:        int64(len(content)),
		})
	}
	sort.Slice(sites, func(i, j int) bool { return sites[i].Name < sites[j].Name })
	return sites, nil
}

// Read devolve o conteudo de um site.
func (m *Manager) Read(name string) (string, error) {
	if !validName(name) {
		return "", ErrInvalid
	}
	content, err := nginxconf.ReadSite(m.root, m.availablePath(name))
	if os.IsNotExist(err) {
		return "", ErrNotFound
	}
	return string(content), err
}

// snapshot guarda o estado de um site para desfazer uma alteracao.
type snapshot struct {
	content []byte
	existed bool
	link    string
	linked  bool
}

func (m *Manager) snapshot(name string) (snapshot, error) {
	var s snapshot
	content, err := os.ReadFile(m.availablePath(name))
	if err == nil {
		s.content, s.existed = content, true
	} else if !os.IsNotExist(err) {
		return s, err
	}
	if link, err := os.Readlink(m.enabledPath(name)); err == nil {
		s.link, s.linked = link, true
	}
	return s, nil
}

func (m *Manager) restore(name string, s snapshot) {
	_ = os.Remove(m.enabledPath(name))
	if s.existed {
		_ = os.WriteFile(m.availablePath(name), s.content, 0644)
	} else {
		_ = os.Remove(m.availablePath(name))
	}
	if s.linked {
		_ = os.Symlink(s.link, m.enabledPath(name))
	}
}

// apply executa change e ativa o nginx; se algo falhar, desfaz.
func (m *Manager) apply(ctx context.Context, name string, change func() error) error {
	before, err := m.snapshot(name)
	if err != nil {
		return err
	}
	if err := change(); err != nil {
		m.restore(name, before)
		return err
	}
	if err := m.activate(ctx); err != nil {
		m.restore(name, before)
		// Recarrega o estado anterior; se tambem falhar, o nginx ja
		// estava a correr com a configuracao antiga (reload recusado).
		_ = m.activate(ctx)
		return fmt.Errorf("%w: o nginx recusou a configuração: %v", ErrInvalid, err)
	}
	return nil
}

func (m *Manager) ensureDirs() error {
	for _, dir := range []string{"sites-available", "sites-enabled"} {
		if err := os.MkdirAll(filepath.Join(m.root, dir), 0755); err != nil {
			return err
		}
	}
	return nil
}

// Save cria ou substitui um site. enable liga o site quando e novo.
func (m *Manager) Save(ctx context.Context, name, content string, enable bool) error {
	if !validName(name) || len(content) == 0 || len(content) > MaxSiteSize {
		return ErrInvalid
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.ensureDirs(); err != nil {
		return err
	}
	if info, err := os.Lstat(m.availablePath(name)); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%w: %s é um link simbólico", ErrConflict, name)
	}
	return m.apply(ctx, name, func() error {
		if err := os.WriteFile(m.availablePath(name), []byte(content), 0644); err != nil {
			return err
		}
		if !enable {
			return nil
		}
		if _, err := os.Lstat(m.enabledPath(name)); err == nil {
			return nil
		}
		// Link relativo: funciona no backend e no container do nginx.
		return os.Symlink("../sites-available/"+name, m.enabledPath(name))
	})
}

// SetEnabled ativa ou desativa um site existente.
func (m *Manager) SetEnabled(ctx context.Context, name string, enabled bool) error {
	if !validName(name) {
		return ErrInvalid
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, err := os.Stat(m.availablePath(name)); os.IsNotExist(err) {
		return ErrNotFound
	}
	if err := m.ensureDirs(); err != nil {
		return err
	}
	return m.apply(ctx, name, func() error {
		_ = os.Remove(m.enabledPath(name))
		if enabled {
			return os.Symlink("../sites-available/"+name, m.enabledPath(name))
		}
		return nil
	})
}

// Delete remove um site desativado.
func (m *Manager) Delete(ctx context.Context, name string) error {
	if !validName(name) {
		return ErrInvalid
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, err := os.Lstat(m.enabledPath(name)); err == nil {
		return fmt.Errorf("%w: desative o site antes de o remover", ErrConflict)
	}
	if err := os.Remove(m.availablePath(name)); os.IsNotExist(err) {
		return ErrNotFound
	} else if err != nil {
		return err
	}
	return nil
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

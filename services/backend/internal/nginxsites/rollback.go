package nginxsites

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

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

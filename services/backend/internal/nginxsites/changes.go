package nginxsites

import (
	"context"
	"fmt"
	"os"
)

// MaxSiteSize limita o tamanho de um site editado pelo painel.
const MaxSiteSize = 256 << 10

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

//go:build linux

package native

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// stopped confirma que nada usa os serviços antes de se apagar o sistema de ficheiros deles.
func stopped(ctx context.Context) error {
	states, err := States(ctx)
	if err != nil {
		return err
	}
	for _, state := range states {
		// Nem «active» nem a meio de parar ou de reiniciar.
		if state.Status != "dead" && state.Status != "failed" {
			return fmt.Errorf("o serviço %s ainda está a correr; nada foi alterado", state.Name)
		}
	}
	return nil
}

// Uninstall retira o programa; os dados só saem com purge.
func Uninstall(ctx context.Context, purge bool) error {
	if os.Geteuid() != 0 {
		return errors.New("a desinstalação precisa de permissões de administrador")
	}
	if err := Control(ctx, "stop"); err != nil {
		return err
	}
	if err := stopped(ctx); err != nil {
		return err
	}
	_ = systemctl(ctx, "disable", Target)
	tunnels, _ := filepath.Glob(ConfigDir + "/tunnels/*.env")
	for _, tunnel := range tunnels {
		_ = systemctl(ctx, "disable", "--now", "bindnet-newt@"+strings.TrimSuffix(filepath.Base(tunnel), ".env")+".service")
	}
	units, _ := filepath.Glob(UnitDir + "/bindnet-*.service")
	paths := append(units, UnitDir+"/"+Target, StateDir+"/rootfs", manifestFile, Program, linkPath)
	if purge {
		paths = append(paths, StateDir, ConfigDir)
	}
	for _, path := range paths {
		if err := os.RemoveAll(path); err != nil {
			return err
		}
	}
	return systemctl(ctx, "daemon-reload")
}

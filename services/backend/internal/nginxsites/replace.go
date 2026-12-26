package nginxsites

import (
	"context"
	"errors"
	"fmt"
	"log"
)

// Toggler e o que a substituicao de sites usa do Manager.
type Toggler interface {
	SetEnabled(ctx context.Context, name string, enabled bool) error
}

// DisableSites desativa sites para dar lugar a outro (os ficheiros ficam em
// sites-available). Se um falhar, reativa os ja desativados.
func DisableSites(ctx context.Context, sites Toggler, names []string) error {
	for i, name := range names {
		if err := sites.SetEnabled(ctx, name, false); err != nil {
			_ = EnableSites(ctx, sites, names[:i])
			return fmt.Errorf("desativar o site %s: %w", name, err)
		}
		log.Printf("[backend] site %s desativado para dar lugar a outro", name)
	}
	return nil
}

// EnableSites volta a ativar sites substituidos; um site que entretanto foi
// apagado e ignorado. Devolve o primeiro erro, depois de tentar todos.
func EnableSites(ctx context.Context, sites Toggler, names []string) error {
	var first error
	for _, name := range names {
		err := sites.SetEnabled(ctx, name, true)
		switch {
		case err == nil:
			log.Printf("[backend] site %s reativado", name)
		case errors.Is(err, ErrNotFound):
			log.Printf("[backend] site substituído %s já não existe; nada a reativar", name)
		default:
			log.Printf("[backend] não foi possível reativar o site %s: %v", name, err)
			if first == nil {
				first = fmt.Errorf("reativar o site %s: %w", name, err)
			}
		}
	}
	return first
}

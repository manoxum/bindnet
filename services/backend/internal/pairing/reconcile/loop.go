package reconcile

import (
	"context"
	"log"
	"time"

	"bindnet/backend/internal/pairing/store"
)

// StartSyncLoop confirma periodicamente o estado de cada emparelhamento do
// outro lado, para os cartoes dos dois paineis mostrarem o estado real:
// um fim do outro lado que nao chegou (no desligado) e detetado aqui, e as
// mudancas de oferta/validade/gateway do outro lado sao copiadas.
func (s *Reconciler) StartSyncLoop(ctx context.Context, interval time.Duration) {
	for {
		if changed := s.SyncOnce(ctx); changed {
			s.Changed()
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
		}
	}
}

func (s *Reconciler) SyncOnce(ctx context.Context) bool {
	pairings, err := store.List(ctx, s.DB)
	if err != nil {
		log.Printf("[backend] emparelhamentos: %v", err)
		return false
	}
	changed := false
	for _, p := range pairings {
		callCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		if s.syncPairing(callCtx, p) {
			changed = true
		}
		cancel()
	}
	locateCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if s.relocate(locateCtx, pairings) {
		changed = true
	}
	return changed
}

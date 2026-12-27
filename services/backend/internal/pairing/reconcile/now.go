package reconcile

import (
	"context"
	"sync"
	"time"

	"bindnet/backend/internal/pairing/store"
)

// syncing evita sincronizacoes simultaneas do mesmo emparelhamento (um aviso
// do outro lado em cima do ciclo periodico).
var syncing sync.Map

// SyncNow sincroniza um emparelhamento ja, fora do ciclo periodico.
func (s *Reconciler) SyncNow(id string) {
	if _, busy := syncing.LoadOrStore(id, true); busy {
		return
	}
	defer syncing.Delete(id)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	p, err := store.Get(ctx, s.DB, id)
	if err != nil {
		return
	}
	if s.syncPairing(ctx, p) {
		s.Changed()
	}
}

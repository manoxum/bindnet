package inbound

import (
	"context"
	"net/http"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/protocol"
	"bindnet/backend/internal/pairing/store"
)

// Notice trata o aviso assinado do outro lado.
func (s *Inbound) Notice(ctx context.Context, r *http.Request, id string) int {
	p, err := store.Get(ctx, s.DB, id)
	if err != nil {
		return http.StatusNotFound
	}
	if p.State != model.StateActive || !protocol.Verified(r, p, nil) {
		return http.StatusUnauthorized
	}
	go s.Sync.SyncNow(id)
	return http.StatusNoContent
}

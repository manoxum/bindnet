package inbound

import (
	"context"
	"errors"
	"net/http"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/protocol"
	"bindnet/backend/internal/pairing/store"
)

// End aplica um fim vindo do outro lado (recusa, cancelamento ou
// revogacao). Revogar exige assinatura; os pendentes so o id.
func (s *Inbound) End(ctx context.Context, r *http.Request, id, action string, body []byte) (int, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	p, err := store.Get(ctx, s.DB, id)
	if err != nil {
		return http.StatusNotFound, err
	}
	transitions := map[string][2]string{
		"decline": {model.StatePendingOut, model.StateDeclinedRemote},
		"cancel":  {model.StatePendingIn, model.StateCancelledRemote},
		"revoke":  {model.StateActive, model.StateRevokedRemote},
	}
	transition := transitions[action]
	if p.State != transition[0] {
		return http.StatusNoContent, nil // ja terminado deste lado: nada a fazer
	}
	if action == "revoke" && !protocol.Verified(r, p, body) {
		return http.StatusUnauthorized, errors.New("assinatura inválida")
	}
	if err := store.SetState(ctx, s.DB, p.ID, transition[1], ""); err != nil {
		return http.StatusInternalServerError, err
	}
	s.Changed()
	return http.StatusNoContent, nil
}

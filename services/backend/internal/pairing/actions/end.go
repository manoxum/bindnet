package actions

import (
	"context"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/netaddr"
	"bindnet/backend/internal/pairing/protocol"
	"bindnet/backend/internal/pairing/store"
)

// End recusa (pedido recebido), cancela (pedido enviado) ou revoga (ativo).
// Vale logo deste lado; o aviso ao outro lado e o melhor esforco e fica a
// ser repetido pelo ciclo de sincronizacao se falhar.
func (s *Actions) End(ctx context.Context, id string) (model.Pairing, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	p, err := store.Get(ctx, s.DB, id)
	if err != nil {
		return p, err
	}
	var state, suffix, key string
	switch p.State {
	case model.StatePendingIn:
		state, suffix = model.StateDeclinedLocal, "/decline"
	case model.StatePendingOut:
		state, suffix = model.StateCancelledLocal, "/cancel"
	case model.StateActive:
		state, suffix, key = model.StateRevokedLocal, "/revoke", p.SharedKey
	default:
		return p, model.ErrConflict
	}
	var notifyErr error
	if !p.Mobile { // o celular le o fim no proximo status
		notifyErr = protocol.CallPeer(ctx, netaddr.Ordered(p), s.PanelPort, "POST", "/"+p.ID+suffix, nil, p.ID, key, nil)
	}
	message := ""
	if notifyErr != nil && !protocol.PeerGone(notifyErr) {
		message = model.NoticePending + notifyErr.Error()
	}
	if err := store.SetState(ctx, s.DB, p.ID, state, message); err != nil {
		return p, err
	}
	p.State, p.LastError = state, message
	s.Changed()
	return p, nil
}

// Forget apaga um emparelhamento que ja terminou.
func (s *Actions) Forget(ctx context.Context, id string) error {
	p, err := store.Get(ctx, s.DB, id)
	if err != nil {
		return err
	}
	if p.State == model.StateActive || p.State == model.StatePendingIn || p.State == model.StatePendingOut {
		return model.ErrConflict
	}
	return store.Delete(ctx, s.DB, id)
}

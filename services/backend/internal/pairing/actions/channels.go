package actions

import (
	"context"
	"errors"
	"fmt"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/netaddr"
	"bindnet/backend/internal/pairing/protocol"
	"bindnet/backend/internal/pairing/store"
)

const maxManualChannels = 8

// AddChannel acrescenta a mao um canal a um emparelhamento ativo («reforco
// de canal»). Antes de guardar confirma que o canal chega mesmo ao Bindnet
// emparelhado: o outro tem de responder ao status com a assinatura da chave
// do emparelhamento (o fingerprint sozinho nao prova nada). O canal fica
// guardado a parte e a sincronizacao nao o substitui.
func (s *Actions) AddChannel(ctx context.Context, id, address string) (model.Pairing, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	p, err := store.Get(ctx, s.DB, id)
	if err != nil {
		return p, err
	}
	if p.State != model.StateActive {
		return p, model.ErrConflict
	}
	channel := netaddr.NormalizeChannel(address)
	switch {
	case channel == "":
		return p, errors.New("use host:porta (rede) ou o endereço do gateway Pangolin (https://dominio)")
	case netaddr.Own(channel):
		return p, errors.New("esse endereço é deste computador")
	case netaddr.Contains(netaddr.Ordered(p), channel):
		return p, errors.New("esse canal já está guardado neste emparelhamento")
	case len(p.ManualChannels) >= maxManualChannels:
		return p, fmt.Errorf("no máximo %d canais acrescentados à mão", maxManualChannels)
	}
	var remote protocol.StatusMessage
	if err := protocol.CallChannel(ctx, channel, s.PanelPort, "GET", "/"+p.ID+"/status", nil, p.ID, p.SharedKey, &remote); err != nil {
		return p, fmt.Errorf("o canal não chegou ao Bindnet emparelhado: %w", err)
	}
	if remote.Fingerprint != p.PeerFingerprint {
		return p, errors.New("o canal responde por outro Bindnet (fingerprint diferente)")
	}
	if !remote.Authenticated || remote.State != model.StateActive {
		return p, errors.New("o canal respondeu, mas não provou a chave deste emparelhamento (Bindnet mais antigo ou emparelhamento já terminado do outro lado)")
	}
	p.ManualChannels = append(p.ManualChannels, channel)
	if err := store.Save(ctx, s.DB, p); err != nil {
		return p, err
	}
	s.Reach.Set(p.ID, false)
	s.Changed()
	return p, nil
}

// RemoveChannel tira um canal acrescentado a mao.
func (s *Actions) RemoveChannel(ctx context.Context, id, address string) (model.Pairing, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	p, err := store.Get(ctx, s.DB, id)
	if err != nil {
		return p, err
	}
	channel := netaddr.NormalizeChannel(address)
	kept := make([]string, 0, len(p.ManualChannels))
	for _, item := range p.ManualChannels {
		if item != channel {
			kept = append(kept, item)
		}
	}
	if len(kept) == len(p.ManualChannels) {
		return p, model.ErrNotFound
	}
	p.ManualChannels = kept
	if err := store.Save(ctx, s.DB, p); err != nil {
		return p, err
	}
	s.Changed()
	return p, nil
}

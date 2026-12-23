package pairing

import (
	"context"
	"errors"
	"fmt"
)

const maxManualChannels = 8

// AddChannel acrescenta a mao um canal a um emparelhamento ativo («reforco
// de canal»). Antes de guardar confirma que o canal chega mesmo ao Bindnet
// emparelhado: o outro tem de responder ao status com a assinatura da chave
// do emparelhamento (o fingerprint sozinho nao prova nada). O canal fica
// guardado a parte e a sincronizacao nao o substitui.
func (s *Service) AddChannel(ctx context.Context, id, address string) (Pairing, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := getPairing(ctx, s.db, id)
	if err != nil {
		return p, err
	}
	if p.State != StateActive {
		return p, ErrConflict
	}
	channel := normalizeChannel(address)
	switch {
	case channel == "":
		return p, errors.New("use host:porta (rede) ou o endereço do gateway Pangolin (https://dominio)")
	case ownChannel(channel):
		return p, errors.New("esse endereço é deste computador")
	case containsChannel(orderedChannels(p), channel):
		return p, errors.New("esse canal já está guardado neste emparelhamento")
	case len(p.ManualChannels) >= maxManualChannels:
		return p, fmt.Errorf("no máximo %d canais acrescentados à mão", maxManualChannels)
	}
	var remote statusMessage
	if err := callChannel(ctx, channel, s.panelPort, "GET", "/"+p.ID+"/status", nil, p.ID, p.SharedKey, &remote); err != nil {
		return p, fmt.Errorf("o canal não chegou ao Bindnet emparelhado: %w", err)
	}
	if remote.Fingerprint != p.PeerFingerprint {
		return p, errors.New("o canal responde por outro Bindnet (fingerprint diferente)")
	}
	if !remote.Authenticated || remote.State != StateActive {
		return p, errors.New("o canal respondeu, mas não provou a chave deste emparelhamento (Bindnet mais antigo ou emparelhamento já terminado do outro lado)")
	}
	p.ManualChannels = append(p.ManualChannels, channel)
	if err := savePairing(ctx, s.db, p); err != nil {
		return p, err
	}
	s.reach.set(p.ID, false)
	s.changed()
	return p, nil
}

// RemoveChannel tira um canal acrescentado a mao.
func (s *Service) RemoveChannel(ctx context.Context, id, address string) (Pairing, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := getPairing(ctx, s.db, id)
	if err != nil {
		return p, err
	}
	channel := normalizeChannel(address)
	kept := make([]string, 0, len(p.ManualChannels))
	for _, item := range p.ManualChannels {
		if item != channel {
			kept = append(kept, item)
		}
	}
	if len(kept) == len(p.ManualChannels) {
		return p, ErrNotFound
	}
	p.ManualChannels = kept
	if err := savePairing(ctx, s.db, p); err != nil {
		return p, err
	}
	s.changed()
	return p, nil
}

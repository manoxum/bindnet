package pairing

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"
)

const probeTimeout = 4 * time.Second

// ChannelStatus e o resultado do teste de um canal do emparelhamento.
type ChannelStatus struct {
	Channel   string `json:"channel"`
	Manual    bool   `json:"manual"`
	Gateway   bool   `json:"gateway"`
	Working   bool   `json:"working"`
	LatencyMs int64  `json:"latencyMs"`
	Error     string `json:"error,omitempty"`
}

// ProbeChannels testa cada canal do emparelhamento em paralelo: um canal so e
// «funcional» se o outro Bindnet responder ao status com o fingerprint certo
// e a assinatura da chave do emparelhamento (como no reforco de canal). A
// ordem devolvida e a de tentativa (diretos primeiro, depois o gateway).
func (s *Service) ProbeChannels(ctx context.Context, id string) ([]ChannelStatus, error) {
	p, err := getPairing(ctx, s.db, id)
	if err != nil {
		return nil, err
	}
	if p.State != StateActive {
		return nil, ErrConflict
	}
	channels := orderedChannels(p)
	result := make([]ChannelStatus, len(channels))
	var wait sync.WaitGroup
	for i, channel := range channels {
		result[i] = ChannelStatus{Channel: channel, Manual: containsChannel(p.ManualChannels, channel), Gateway: strings.HasPrefix(channel, "https://")}
		wait.Add(1)
		go func(i int, channel string) {
			defer wait.Done()
			started := time.Now()
			probe, cancel := context.WithTimeout(ctx, probeTimeout)
			defer cancel()
			var remote statusMessage
			err := callChannel(probe, channel, s.panelPort, "GET", "/"+p.ID+"/status", nil, p.ID, p.SharedKey, &remote)
			switch {
			case err != nil:
				result[i].Error = err.Error()
			case remote.Fingerprint != p.PeerFingerprint:
				result[i].Error = "responde por outro Bindnet"
			case !remote.Authenticated || remote.State != StateActive:
				result[i].Error = errors.New("não provou a chave do emparelhamento").Error()
			default:
				result[i].Working, result[i].LatencyMs = true, time.Since(started).Milliseconds()
			}
		}(i, channel)
	}
	wait.Wait()
	return result, nil
}

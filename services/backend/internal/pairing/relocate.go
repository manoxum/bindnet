package pairing

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"
)

// Os canais de um Bindnet (IPs) mudam de um dia para o outro; o que nao muda
// e o fingerprint. Quando todos os canais guardados de um emparelhamento
// ativo deixam de responder, procura-se na rede o fingerprint e o novo canal
// so e aceite se o outro provar a chave do emparelhamento (resposta de
// status assinada): o fingerprint localiza, a assinatura prova.

// Found e um Bindnet visto na rede (busca do worker).
type Found struct {
	Address     string `json:"address"`
	Fingerprint string `json:"fingerprint"`
	NodeName    string `json:"nodeName"`
}

// Locator procura Bindnets na rede (ver cmd/backend).
type Locator func(ctx context.Context) ([]Found, error)

// SetLocator liga a busca na rede a este servico.
func (s *Service) SetLocator(locate Locator) { s.locate = locate }

// locateCooldown evita varrer a rede a cada ciclo.
const locateCooldown = 5 * time.Minute

type reachState struct {
	mu       sync.Mutex
	failing  map[string]bool
	lastScan time.Time
}

// set regista se o canal falha e devolve o estado anterior.
func (r *reachState) set(id string, failing bool) (was bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failing == nil {
		r.failing = map[string]bool{}
	}
	was = r.failing[id]
	if failing {
		r.failing[id] = true
	} else {
		delete(r.failing, id)
	}
	return was
}

func (r *reachState) isFailing(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.failing[id]
}

// due diz se ja pode varrer a rede de novo, e marca a varredura.
func (r *reachState) due(now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if now.Sub(r.lastScan) < locateCooldown {
		return false
	}
	r.lastScan = now
	return true
}

// peerIsExpected confirma, antes de dar um emparelhamento por terminado, que
// um dos canais responde mesmo pelo Bindnet esperado: o IP guardado pode ter
// passado para outro servidor, cuja recusa nao vale como a do outro lado.
func (s *Service) peerIsExpected(ctx context.Context, p Pairing, channels []string) bool {
	for _, channel := range channels {
		var identity identityMessage
		if err := callChannel(ctx, channel, s.panelPort, "GET", "/identity", nil, "", "", &identity); err == nil && identity.Fingerprint == p.PeerFingerprint {
			return true
		}
	}
	return false
}

// relocate procura na rede os emparelhamentos ativos sem canal que responda.
func (s *Service) relocate(ctx context.Context, pairings []Pairing) bool {
	if s.locate == nil {
		return false
	}
	now := time.Now()
	var lost []Pairing
	for _, p := range pairings {
		if p.Live(now) && s.reach.isFailing(p.ID) {
			lost = append(lost, p)
		}
	}
	if len(lost) == 0 || !s.reach.due(now) {
		return false
	}
	found, err := s.locate(ctx)
	if err != nil {
		log.Printf("[backend] emparelhamentos: busca na rede falhou: %v", err)
		return false
	}
	changed := false
	for _, p := range lost {
		for _, candidate := range found {
			if candidate.Fingerprint == p.PeerFingerprint && s.adoptChannel(ctx, p, candidate.Address) {
				changed = true
				break
			}
		}
	}
	return changed
}

// adoptChannel experimenta um canal novo e, se o outro lado o provar com a
// chave do emparelhamento, passa a usa-lo.
func (s *Service) adoptChannel(ctx context.Context, p Pairing, address string) bool {
	channel := normalizeChannel(address)
	if channel == "" || ownChannel(channel) || containsChannel(p.Channels, channel) {
		return false
	}
	var remote statusMessage
	err := callChannel(ctx, channel, s.panelPort, "GET", "/"+p.ID+"/status", nil, p.ID, p.SharedKey, &remote)
	if err == nil && (!remote.Authenticated || remote.Fingerprint != p.PeerFingerprint || remote.State != StateActive) {
		err = errors.New("o canal não provou a chave do emparelhamento")
	}
	if err != nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	current, err := getPairing(ctx, s.db, p.ID)
	if err != nil || current.State != StateActive {
		return false
	}
	current.Channels = mergeChannels([]string{channel}, withoutOwn(cleanChannels(remote.Channels)))
	now := time.Now()
	current.LastContactAt, current.LastError = &now, ""
	if savePairing(ctx, s.db, current) != nil {
		return false
	}
	s.reach.set(p.ID, false)
	log.Printf("[backend] emparelhamento %s: %s reencontrado em %s", p.ID, p.PeerName, channel)
	return true
}

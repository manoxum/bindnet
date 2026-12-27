package hub

import (
	"sort"
	"time"
)

func (h *Hub) Remove(shareID string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	_, ok := h.shares[shareID]
	h.removeLocked(shareID)
	// Lapide: um browser com a partilha guardada nao a ressuscita depois de o
	// operador a retirar.
	h.removed[shareID] = time.Now()
	for id, at := range h.removed {
		if time.Since(at) > 30*24*time.Hour {
			delete(h.removed, id)
		}
	}
	return ok
}

func (h *Hub) snapshotLocked(s *Share) Share {
	cp := *s
	if c := h.clients[s.ClientID]; c != nil && c.ch != nil {
		cp.Online = true
	}
	for _, t := range h.transfers {
		if t.shareID == s.ID {
			cp.Active++
		}
	}
	return cp
}

// List devolve as partilhas, a mais recente primeiro.
func (h *Hub) List() []Share {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]Share, 0, len(h.shares))
	for _, s := range h.shares {
		out = append(out, h.snapshotLocked(s))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out
}

func (h *Hub) ByToken(token string) (Share, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.shares[h.tokens[token]]
	if s == nil {
		return Share{}, false
	}
	return h.snapshotLocked(s), true
}

func (h *Hub) Online(shareID string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.shares[shareID]
	if s == nil {
		return false
	}
	c := h.clients[s.ClientID]
	return c != nil && c.ch != nil
}

// SetPublic liga ou desliga a disponibilizacao pelo link do gateway.
func (h *Hub) SetPublic(shareID string, enabled bool) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.shares[shareID]
	if s == nil {
		return false
	}
	s.PublicLink = enabled
	return true
}

func (h *Hub) CountDownload(shareID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if s := h.shares[shareID]; s != nil {
		s.Downloads++
	}
}

package hub

import (
	"sync"
	"time"
)

type relayClient struct {
	id       string
	ch       chan Event
	gen      int
	lastSeen time.Time
}

// Hub guarda partilhas, abas ligadas e transferencias em curso.
type Hub struct {
	mu        sync.Mutex
	shares    map[string]*Share
	tokens    map[string]string
	clients   map[string]*relayClient
	transfers map[string]*Transfer
	removed   map[string]time.Time
}

func New() *Hub {
	h := &Hub{
		shares:    map[string]*Share{},
		tokens:    map[string]string{},
		clients:   map[string]*relayClient{},
		transfers: map[string]*Transfer{},
		removed:   map[string]time.Time{},
	}
	go func() {
		for range time.Tick(30 * time.Second) {
			h.reap(time.Now())
		}
	}()
	return h
}

// Attach liga (ou religa) a aba `clientID`; devolve o canal de eventos e a
// geracao, que Detach usa para ignorar ligacoes antigas ja substituidas.
func (h *Hub) Attach(clientID string) (<-chan Event, int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := h.clients[clientID]
	if c == nil {
		c = &relayClient{id: clientID}
		h.clients[clientID] = c
	}
	if c.ch != nil {
		close(c.ch)
	}
	c.gen++
	c.ch = make(chan Event, 32)
	c.lastSeen = time.Now()
	return c.ch, c.gen
}

func (h *Hub) Detach(clientID string, gen int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if c := h.clients[clientID]; c != nil && c.gen == gen && c.ch != nil {
		close(c.ch)
		c.ch = nil
		c.lastSeen = time.Now()
	}
}

// reap remove as partilhas das abas offline ha demasiado tempo.
func (h *Hub) reap(now time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, c := range h.clients {
		if c.ch == nil && now.Sub(c.lastSeen) > relayOfflineGrace {
			for sid, s := range h.shares {
				if s.ClientID == id {
					h.removeLocked(sid)
				}
			}
			delete(h.clients, id)
		}
	}
}

func (h *Hub) removeLocked(shareID string) {
	if s := h.shares[shareID]; s != nil {
		delete(h.tokens, s.Token)
		delete(h.shares, shareID)
		for _, t := range h.transfers {
			if t.shareID == shareID {
				t.cancel()
			}
		}
	}
}

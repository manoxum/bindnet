package hub

import (
	"errors"
	"sync"

	"bindnet/backend/internal/files/naming"
)

// Event e o pedido que o backend envia (SSE) a aba dona do ficheiro.
type Event struct {
	Type     string `json:"type"` // pull
	Transfer string `json:"transfer"`
	Share    string `json:"share"`
	Entry    int    `json:"entry"`
	Start    int64  `json:"start"`
	End      int64  `json:"end"`
}

type relayChunk struct {
	data []byte
	ack  chan error
}

type Transfer struct {
	id        string
	shareID   string
	total     int64
	mu        sync.Mutex
	next      int64
	in        chan relayChunk
	cancelled chan struct{}
	once      sync.Once
}

func (t *Transfer) cancel() { t.once.Do(func() { close(t.cancelled) }) }

// Pull pede a aba dona o intervalo [start,end) da entrada `entry`.
func (h *Hub) Pull(shareID string, entry int, start, end int64) (*Transfer, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.shares[shareID]
	if s == nil || entry < 0 || entry >= len(s.Entries) {
		return nil, errors.New("partilha inexistente")
	}
	c := h.clients[s.ClientID]
	if c == nil || c.ch == nil {
		return nil, ErrOffline
	}
	t := &Transfer{id: naming.NewToken()[:24], shareID: shareID, total: end - start, next: start, in: make(chan relayChunk), cancelled: make(chan struct{})}
	select {
	case c.ch <- Event{Type: "pull", Transfer: t.id, Share: shareID, Entry: entry, Start: start, End: end}:
	default:
		return nil, ErrOffline
	}
	h.transfers[t.id] = t
	return t, nil
}

func (h *Hub) Finish(t *Transfer) {
	t.cancel()
	h.mu.Lock()
	delete(h.transfers, t.id)
	h.mu.Unlock()
}

func (h *Hub) Transfer(id string) *Transfer {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.transfers[id]
}

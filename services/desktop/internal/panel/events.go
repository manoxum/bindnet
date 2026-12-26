package panel

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// hub acorda as janelas abertas; cada uma lê depois o estado mais recente.
type hub struct {
	mu      sync.Mutex
	waiting map[chan struct{}]bool
}

func (h *hub) join() chan struct{} {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.waiting == nil {
		h.waiting = map[chan struct{}]bool{}
	}
	wake := make(chan struct{}, 1)
	wake <- struct{}{}
	h.waiting[wake] = true
	return wake
}

func (h *hub) leave(wake chan struct{}) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.waiting, wake)
}

func (h *hub) notify() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for wake := range h.waiting {
		select {
		case wake <- struct{}{}:
		default:
		}
	}
}

func (s *Server) stream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "sem suporte a eventos", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	wake := s.events.join()
	defer s.events.leave(wake)
	alive := time.NewTicker(20 * time.Second)
	defer alive.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-alive.C:
			fmt.Fprint(w, ": \n\n")
		case <-wake:
			data, err := json.Marshal(s.App.State())
			if err != nil {
				return
			}
			fmt.Fprintf(w, "data: %s\n\n", data)
			// Um envio muda de estado a cada bloco: a janela não precisa de todos.
			time.Sleep(80 * time.Millisecond)
		}
		flusher.Flush()
	}
}

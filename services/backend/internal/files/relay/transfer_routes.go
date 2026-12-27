package relay

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"bindnet/backend/internal/files/relay/hub"
)

// registerTransferRoutes: canal de eventos da aba dona e os blocos que ela envia.
func registerTransferRoutes(mux *http.ServeMux, session func(http.HandlerFunc) http.HandlerFunc, svc *Service) {
	mux.HandleFunc("GET /api/files/relay/events", session(func(w http.ResponseWriter, r *http.Request) {
		relayEvents(w, r, svc)
	}))
	mux.HandleFunc("PUT /api/files/relay/transfers/{id}", session(func(w http.ResponseWriter, r *http.Request) {
		t := svc.relay.Transfer(r.PathValue("id"))
		if t == nil {
			http.Error(w, "transferencia terminada ou inexistente", http.StatusGone)
			return
		}
		offset, err := strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64)
		if err != nil || offset < 0 {
			http.Error(w, "offset invalido", http.StatusBadRequest)
			return
		}
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, hub.MaxChunk))
		if err != nil || len(data) == 0 {
			http.Error(w, "bloco invalido", http.StatusBadRequest)
			return
		}
		if err := svc.relay.Push(r.Context(), t, offset, data); err != nil {
			status := http.StatusGone
			if err.Error() == "offset inesperado" {
				status = http.StatusConflict
			}
			http.Error(w, err.Error(), status)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
}

// relayEvents e o canal SSE por onde o backend pede bytes a aba dona.
func relayEvents(w http.ResponseWriter, r *http.Request, svc *Service) {
	flusher, ok := w.(http.Flusher)
	clientID := r.URL.Query().Get("client")
	if !ok || len(clientID) < 8 || len(clientID) > 64 {
		http.Error(w, "cliente invalido", http.StatusBadRequest)
		return
	}
	ch, gen := svc.relay.Attach(clientID)
	defer svc.relay.Detach(clientID, gen)
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("X-Accel-Buffering", "no")
	fmt.Fprint(w, ": ligado\n\n")
	flusher.Flush()
	keepalive := time.NewTicker(15 * time.Second)
	defer keepalive.Stop()
	for {
		select {
		case ev, open := <-ch:
			if !open {
				return
			}
			data, _ := json.Marshal(ev)
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		case <-keepalive.C:
			fmt.Fprint(w, ": ka\n\n")
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}

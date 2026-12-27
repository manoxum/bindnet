package hub

import (
	"context"
	"fmt"
	"io"
	"time"
)

// Stream copia os blocos enviados pela aba para `w`. begin e chamado uma so
// vez, depois do primeiro bloco (ou logo se nao ha bytes), para o chamador
// poder ainda responder com um erro HTTP se a aba nunca responder.
func (h *Hub) Stream(ctx context.Context, t *Transfer, w io.Writer, begin func()) (int64, error) {
	var written int64
	started := false
	start := func() {
		if !started {
			started = true
			if begin != nil {
				begin()
			}
		}
	}
	if t.total == 0 {
		start()
		return 0, nil
	}
	for written < t.total {
		timer := time.NewTimer(relayChunkTimeout)
		select {
		case c := <-t.in:
			timer.Stop()
			start()
			n, err := w.Write(c.data)
			written += int64(n)
			c.ack <- err
			if err != nil {
				return written, err
			}
		case <-ctx.Done():
			timer.Stop()
			return written, ctx.Err()
		case <-t.cancelled:
			timer.Stop()
			return written, ErrOffline
		case <-timer.C:
			return written, ErrTimeout
		}
	}
	return written, nil
}

// Push entrega um bloco vindo da aba dona e espera que seja escrito no cliente.
func (h *Hub) Push(ctx context.Context, t *Transfer, offset int64, data []byte) error {
	t.mu.Lock()
	if offset != t.next {
		t.mu.Unlock()
		return fmt.Errorf("offset inesperado")
	}
	t.next += int64(len(data))
	t.mu.Unlock()
	c := relayChunk{data: data, ack: make(chan error, 1)}
	select {
	case t.in <- c:
	case <-t.cancelled:
		return ErrOffline
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case err := <-c.ack:
		return err
	case <-t.cancelled:
		return ErrOffline
	case <-ctx.Done():
		return ctx.Err()
	}
}

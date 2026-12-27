package mobilevpn

import (
	"context"
	"io"
	"log"
	"net/http"
	"time"

	"bindnet/backend/internal/pairing"
	"bindnet/backend/internal/vpn"
)

type channel struct{ close func() }

func (s *Service) allowed(ctx context.Context, id string) bool {
	if _, live := s.pairings.MobileLive(ctx, id); !live {
		return false
	}
	grant, err := loadGrant(ctx, s.db, id)
	return err == nil && grant.State == StateAllowed
}

func (s *Service) connected(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.channels[id] != nil
}

func (s *Service) drop(id string) {
	s.mu.Lock()
	open := s.channels[id]
	s.mu.Unlock()
	if open != nil {
		open.close()
	}
}

// relay liga o celular ao vpn-egress ate um dos lados fechar ou a permissao
// acabar. Uma ligacao nova do mesmo celular substitui a anterior.
func (s *Service) relay(w http.ResponseWriter, p pairing.Pairing, upstream io.ReadWriteCloser) {
	defer upstream.Close()
	rc := http.NewResponseController(w)
	conn, buffered, err := rc.Hijack()
	if err != nil {
		log.Printf("[backend] vpn do celular %s: %v", p.PeerName, err)
		return
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Time{})
	if _, err := io.WriteString(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: "+vpn.MobileUpgrade+"\r\nConnection: Upgrade\r\n\r\n"); err != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	mine := &channel{close: cancel}
	s.mu.Lock()
	previous := s.channels[p.ID]
	s.channels[p.ID] = mine
	s.mu.Unlock()
	if previous != nil {
		previous.close()
	}
	defer func() {
		s.mu.Lock()
		if s.channels[p.ID] == mine {
			delete(s.channels, p.ID)
		}
		s.mu.Unlock()
	}()
	go func() { _, _ = io.Copy(upstream, buffered.Reader); cancel() }()
	go func() { _, _ = io.Copy(conn, upstream); cancel() }()
	ticker := time.NewTicker(recheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !s.allowed(ctx, p.ID) {
				return
			}
		}
	}
}

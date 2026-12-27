package node

import (
	"context"
	"sync"
	"time"

	"bindnet/backend/internal/dns"
	"bindnet/backend/internal/meshmode"
)

const modeCacheTTL = 3 * time.Second

// modeCache le o modo da malha do dns_config com uma cache curta: o painel
// altera-o sem reiniciar nada e o authorize corre a cada pedido do nginx.
type ModeCache struct {
	mu     sync.Mutex
	mode   meshmode.Mode
	readAt time.Time
	loaded bool
}

// MeshMode devolve o modo da malha; se a leitura falhar mantem o ultimo
// valor lido (ou "both", o comportamento de sempre, se nunca leu).
func (s *Node) MeshMode(ctx context.Context) meshmode.Mode {
	s.Modes.mu.Lock()
	defer s.Modes.mu.Unlock()
	if s.Modes.loaded && time.Since(s.Modes.readAt) < modeCacheTTL {
		return s.Modes.mode
	}
	settings, err := dns.HostDNSConfig(ctx, s.DB)
	if err != nil {
		if s.Modes.loaded {
			return s.Modes.mode
		}
		return meshmode.Both
	}
	s.Modes.mode, s.Modes.readAt, s.Modes.loaded = meshmode.Parse(settings[meshmode.Key]), time.Now(), true
	return s.Modes.mode
}

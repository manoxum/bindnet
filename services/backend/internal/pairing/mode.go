package pairing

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
type modeCache struct {
	mu     sync.Mutex
	mode   meshmode.Mode
	readAt time.Time
	loaded bool
}

// meshMode devolve o modo da malha; se a leitura falhar mantem o ultimo
// valor lido (ou "both", o comportamento de sempre, se nunca leu).
func (s *Service) meshMode(ctx context.Context) meshmode.Mode {
	s.modes.mu.Lock()
	defer s.modes.mu.Unlock()
	if s.modes.loaded && time.Since(s.modes.readAt) < modeCacheTTL {
		return s.modes.mode
	}
	settings, err := dns.HostDNSConfig(ctx, s.db)
	if err != nil {
		if s.modes.loaded {
			return s.modes.mode
		}
		return meshmode.Both
	}
	s.modes.mode, s.modes.readAt, s.modes.loaded = meshmode.Parse(settings[meshmode.Key]), time.Now(), true
	return s.modes.mode
}

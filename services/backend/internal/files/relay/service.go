package relay

import (
	"bindnet/backend/internal/files/relay/hub"
	"bindnet/backend/internal/files/storage"
)

// Service junta aos ficheiros guardados as partilhas servidas em fluxo a
// partir do browser de quem partilha.
type Service struct {
	*storage.Service
	relay *hub.Hub
}

func NewService(svc *storage.Service) *Service { return &Service{Service: svc, relay: hub.New()} }

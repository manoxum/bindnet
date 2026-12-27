package boxes

import (
	"bindnet/backend/internal/files/hostdir"
	"bindnet/backend/internal/files/storage"
)

// Service junta aos ficheiros guardados a pasta do host das caixas.
type Service struct {
	*storage.Service
	host hostdir.HostDir
}

func NewService(svc *storage.Service) *Service { return &Service{Service: svc} }

// UseHostDir liga a pasta do host para onde as caixas de rececao copiam.
func (s *Service) UseHostDir(h hostdir.HostDir) {
	s.host = h
}

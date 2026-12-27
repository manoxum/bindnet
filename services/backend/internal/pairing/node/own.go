package node

import (
	"context"
	"fmt"

	"bindnet/backend/internal/pairing/model"
	"bindnet/backend/internal/pairing/store"
)

// CheckOwnServices garante que so se oferecem nomes expostos na malha.
func (s *Node) CheckOwnServices(ctx context.Context, services []string) error {
	for _, name := range services {
		var exists bool
		if err := s.DB.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM mesh_exposures WHERE fqdn = $1)`, name).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("%s não é um serviço exposto na malha por este Bindnet", name)
		}
	}
	return nil
}

func (s *Node) ActiveWith(ctx context.Context, fingerprint string) (bool, error) {
	pairings, err := store.List(ctx, s.DB)
	if err != nil {
		return false, err
	}
	for _, p := range pairings {
		if p.PeerFingerprint == fingerprint && p.State == model.StateActive {
			return true, nil
		}
	}
	return false, nil
}

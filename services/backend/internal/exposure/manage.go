package exposure

import (
	"context"
	"fmt"
	"log"
	"time"

	"bindnet/backend/internal/exposure/naming"
	"bindnet/backend/internal/exposure/registry"
	"bindnet/backend/internal/exposure/sites"
)

// Create expoe service como name.zone (zone vazia: a primeira da malha).
func (s *Service) Create(ctx context.Context, service, name, zone string) (registry.Exposure, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	config, zones, err := s.config(ctx)
	if err != nil {
		return registry.Exposure{}, err
	}
	if len(zones) == 0 {
		return registry.Exposure{}, fmt.Errorf("%w: defina a zona da malha em DNS (DOMAINS, ex.: xcosta.bnet.com)", ErrInvalid)
	}
	if zone == "" {
		zone = zones[0]
	}
	if !naming.InZone(zone, zones) {
		return registry.Exposure{}, fmt.Errorf("%w: %s não é uma zona da malha deste nó", ErrInvalid, zone)
	}
	fqdn, err := naming.BuildFQDN(name, zone)
	if err != nil {
		return registry.Exposure{}, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	existing, err := registry.List(ctx, s.db)
	if err != nil {
		return registry.Exposure{}, err
	}
	wildcard, err := s.prepare(ctx, service, fqdn, zones, takenNames(existing))
	if err != nil {
		_ = sites.Remove(s.root, fqdn)
		return registry.Exposure{}, err
	}
	item := registry.Exposure{FQDN: fqdn, Service: service, Source: registry.SourceManual, Wildcard: wildcard}
	if err := registry.Insert(ctx, s.db, item); err != nil {
		_ = sites.Remove(s.root, fqdn)
		return registry.Exposure{}, err
	}
	if err := s.activate(ctx, config); err != nil {
		// nginx -t falhou ou o reload nao correu: desfaz para nao deixar um
		// site invalido em sites-enabled (derrubaria o nginx no proximo arranque).
		_ = sites.Remove(s.root, fqdn)
		_ = registry.Delete(ctx, s.db, fqdn)
		return registry.Exposure{}, fmt.Errorf("o nginx recusou a exposição: %w", err)
	}
	log.Printf("[backend] servico %s exposto na malha como %s", service, fqdn)
	item.CreatedAt = time.Now().Format(time.RFC3339)
	return item, nil
}

// Remove apaga a exposicao e recarrega o nginx.
func (s *Service) Remove(ctx context.Context, fqdn string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	config, _, err := s.config(ctx)
	if err != nil {
		return err
	}
	if err := sites.Remove(s.root, fqdn); err != nil {
		return err
	}
	if err := registry.Delete(ctx, s.db, fqdn); err != nil {
		return err
	}
	log.Printf("[backend] exposicao %s removida da malha", fqdn)
	return s.activate(ctx, config)
}

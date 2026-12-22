package exposure

import (
	"context"
	"log"
	"strings"
	"time"

	"bindnet/backend/internal/dns"
)

// Exposicao automatica: com MESH_AUTO_EXPOSE=true, cada servico local sob um
// TLD local ganha o nome <subdominio>.<zona da malha> (admin.drcae.local.com
// -> admin.drcae.xcosta.bnet.com). Servicos internos (painel, nginx-ui,
// MinIO) ficam de fora; nomes que ja tem dono no nginx tambem.

// ReconcileResult resume o que uma reconciliacao mudou.
type ReconcileResult struct {
	Added   []string `json:"added"`
	Removed []string `json:"removed"`
	Skipped []string `json:"skipped"`
}

// desiredAuto calcula service -> fqdn das exposicoes automaticas.
func desiredAuto(hosts []string, localTLDs, zones []string) map[string]string {
	desired := map[string]string{}
	if len(zones) == 0 {
		return desired
	}
	for _, host := range hosts {
		if internalServices[host] || inZone(host, zones) {
			continue
		}
		name, ok := AutoName(host, localTLDs)
		if !ok {
			continue
		}
		if fqdn, err := BuildFQDN(name, zones[0]); err == nil {
			desired[fqdn] = host
		}
	}
	return desired
}

// Reconcile aplica o estado automatico: cria as exposicoes que faltam e
// remove as automaticas que deixaram de valer (ou todas, se desligado).
func (s *Service) Reconcile(ctx context.Context) (ReconcileResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := ReconcileResult{Added: []string{}, Removed: []string{}, Skipped: []string{}}
	config, zones, err := s.config(ctx)
	if err != nil {
		return result, err
	}
	existing, err := listExposures(ctx, s.db)
	if err != nil {
		return result, err
	}
	desired := map[string]string{}
	if autoExposeEnabled(config) {
		hosts, wildcards := dns.NginxNames(s.root)
		desired = desiredAuto(append(hosts, wildcards...), LocalTLDs(config[dns.KeyLocalTLDs]), zones)
	}

	taken := takenNames(existing)
	for _, item := range existing {
		if item.Source != SourceAuto || desired[item.FQDN] == item.Service {
			continue
		}
		if err := removeSite(s.root, item.FQDN); err != nil {
			return result, err
		}
		if err := deleteExposure(ctx, s.db, item.FQDN); err != nil {
			return result, err
		}
		delete(taken, item.FQDN)
		result.Removed = append(result.Removed, item.FQDN)
	}
	for fqdn, service := range desired {
		if taken[fqdn] {
			continue
		}
		wildcard, err := s.prepare(ctx, service, fqdn, zones, taken)
		if err != nil {
			_ = removeSite(s.root, fqdn)
			log.Printf("[backend] exposicao automatica de %s ignorada: %v", service, err)
			result.Skipped = append(result.Skipped, fqdn)
			continue
		}
		if err := insertExposure(ctx, s.db, Exposure{FQDN: fqdn, Service: service, Source: SourceAuto, Wildcard: wildcard}); err != nil {
			_ = removeSite(s.root, fqdn)
			return result, err
		}
		taken[fqdn] = true
		result.Added = append(result.Added, fqdn)
	}
	if len(result.Added) == 0 && len(result.Removed) == 0 {
		return result, nil
	}
	if err := s.activate(ctx, config); err != nil {
		for _, fqdn := range result.Added {
			_ = removeSite(s.root, fqdn)
			_ = deleteExposure(ctx, s.db, fqdn)
		}
		return result, err
	}
	log.Printf("[backend] exposicao automatica: %d adicionada(s), %d removida(s)", len(result.Added), len(result.Removed))
	return result, nil
}

// StartAutoLoop reconcilia periodicamente para apanhar sites novos do
// nginx-ui enquanto a exposicao automatica estiver ligada.
func (s *Service) StartAutoLoop(ctx context.Context, interval time.Duration) {
	last := ""
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(interval):
		}
		config, err := dns.HostDNSConfig(ctx, s.db)
		if err != nil || !autoExposeEnabled(config) {
			last = ""
			continue
		}
		// So reconcilia quando os sites do nginx ou as zonas mudaram, para nao
		// repetir avisos de nomes ignorados a cada ciclo.
		hosts, wildcards := dns.NginxNames(s.root)
		signature := strings.Join(append(hosts, wildcards...), ",") + "|" + config[dns.KeyDomains] + "|" + config[dns.KeyLocalTLDs]
		if signature == last {
			continue
		}
		last = signature
		if _, err := s.Reconcile(ctx); err != nil {
			log.Printf("[backend] exposicao automatica falhou: %v", err)
		}
	}
}

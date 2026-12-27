package meshtunnel

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"bindnet/backend/internal/dns"
	"bindnet/backend/internal/meshmode"
	"bindnet/backend/internal/meshtunnel/entrances"
	"bindnet/backend/internal/meshtunnel/sites"
	"bindnet/backend/internal/meshtunnel/tunnels"
)

// Reconcile cria, atualiza e remove os sites de tunel conforme as rotas da
// malha e ativa o nginx (nginx -t antes) quando algo mudou. mesh_tunnels so
// e escrita depois do reload: o dns-provider so passa a responder com IP
// local quando o nginx ja atende a zona.
func (s *Service) Reconcile(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	config, err := dns.HostDNSConfig(ctx, s.db)
	if err != nil {
		return err
	}
	routes, err := tunnels.LoadRoutes(ctx, s.db)
	if err != nil {
		return err
	}
	if !meshmode.Parse(config[meshmode.Key]).CanReceive() {
		// Malha sem receber: nenhum servico remoto tem tunel (os que havia
		// saem do nginx e do DNS neste ciclo).
		routes = nil
	}
	existing, err := tunnels.List(ctx, s.db)
	if err != nil {
		return err
	}
	paired, err := s.withPairings(ctx, tunnels.Desired(routes, s.scope(config)), routes)
	if err != nil {
		return err
	}
	desired := map[string]tunnels.Tunnel{}
	for _, tunnel := range paired {
		desired[tunnel.Domain] = tunnel
	}
	current := map[string]tunnels.Tunnel{}
	var removed []string
	for _, tunnel := range existing {
		current[tunnel.Domain] = tunnel
		if _, keep := desired[tunnel.Domain]; keep {
			continue
		}
		// Sai do DNS antes de sair do nginx: os nomes voltam a ser
		// encaminhados pela malha.
		if err := tunnels.Delete(ctx, s.db, tunnel.Domain); err != nil {
			return err
		}
		if err := tunnels.RemoveSite(s.root, tunnel.Domain); err != nil {
			return err
		}
		removed = append(removed, tunnel.Domain)
	}
	var written []tunnels.Tunnel
	for _, tunnel := range desired {
		site := tunnels.Render(tunnel)
		if _, ok := current[tunnel.Domain]; ok && tunnels.SiteContent(s.root, tunnel.Domain) == site {
			continue
		}
		if err := s.ensureCert(tunnels.CertificateName(tunnel), tunnels.CertificateDomains(tunnel)); err != nil {
			log.Printf("[backend] tunel de %s ignorado: falha ao emitir o certificado: %v", tunnel.Domain, err)
			continue
		}
		if err := tunnels.WriteSite(s.root, tunnel.Domain, site); err != nil {
			return err
		}
		written = append(written, tunnel)
	}
	gatewayChanged, gatewayWritten, err := s.syncGateway(ctx, config)
	if err != nil {
		log.Printf("[backend] gateway da malha: %v", err)
	}
	directChanged, err := s.syncDirect(ctx)
	if err != nil {
		log.Printf("[backend] canal direto da malha: %v", err)
	}
	if len(written) == 0 && len(removed) == 0 && !gatewayChanged && !directChanged {
		return nil
	}
	if err := s.worker.Call(ctx, http.MethodPost, "/edge/activate", config, nil); err != nil {
		// Nao deixa um site invalido em sites-enabled; os que ja existiam
		// voltam no proximo ciclo.
		for _, tunnel := range written {
			_ = tunnels.RemoveSite(s.root, tunnel.Domain)
			_ = tunnels.Delete(ctx, s.db, tunnel.Domain)
		}
		if gatewayWritten {
			_ = sites.Remove(s.root, entrances.GatewaySiteName)
		}
		if directChanged {
			_ = sites.Remove(s.root, entrances.DirectSiteName)
		}
		return fmt.Errorf("falha ao ativar os tuneis no nginx: %w", err)
	}
	for _, tunnel := range written {
		if err := tunnels.Upsert(ctx, s.db, tunnel); err != nil {
			return err
		}
	}
	log.Printf("[backend] tuneis da malha: %d escrito(s), %d removido(s); gateway alterado: %v", len(written), len(removed), gatewayChanged)
	return nil
}

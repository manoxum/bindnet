package meshtunnel

import (
	"context"
	"fmt"
	"strings"

	"bindnet/backend/internal/dns"
	"bindnet/backend/internal/exposure"
	"bindnet/backend/internal/platform/config"
)

// syncGateway grava, atualiza ou remove o site do gateway reverso conforme
// mesh_gateway. changed pede reload do nginx; written diz se o site foi
// gravado agora (para o remover se o nginx o recusar).
func (s *Service) syncGateway(ctx context.Context, settings map[string]string) (changed, written bool, err error) {
	gateway, err := loadGateway(ctx, s.db)
	if err != nil {
		return false, false, err
	}
	current := namedSiteContent(s.root, gatewaySiteName)
	publicURL := normalizeGateway(gateway.PublicURL)
	if publicURL == "" {
		if current == "" {
			return false, false, nil
		}
		return true, false, removeNamedSite(s.root, gatewaySiteName)
	}
	exposed, err := loadExposedNames(ctx, s.db)
	if err != nil {
		return false, false, err
	}
	domains := strings.FieldsFunc(settings[dns.KeyDomains], func(r rune) bool { return r == ',' || r == ' ' || r == '\n' })
	hosts, wildcards := dns.NginxNames(s.root)
	names := gatewayNames(domains, exposed, hosts, wildcards, exposure.LocalTLDs(settings[dns.KeyLocalTLDs]))
	phone, plain, err := s.phoneNames(ctx)
	if err != nil {
		return false, false, err
	}
	site := renderGateway(publicURL, mergeNames(names, phone), plain, config.Getenv("DISCOVER_PORT", "8531"), config.Getenv("BACKEND_PORT", "8090"))
	if current == site {
		return false, false, nil
	}
	if err := s.ensureCert(gatewayCertificateName, []string{GatewayDomain}); err != nil {
		return false, false, fmt.Errorf("falha ao emitir o certificado do gateway: %w", err)
	}
	if err := writeNamedSite(s.root, gatewaySiteName, site); err != nil {
		return false, false, err
	}
	return true, true, nil
}

// GatewayDomain e o dominio local que o recurso Pangolin deve entregar.
func (s *Service) GatewayDomain() string { return GatewayDomain }

// Gateway devolve o gateway escolhido e se o site esta ativo.
func (s *Service) Gateway(ctx context.Context) (Gateway, error) {
	gateway, err := loadGateway(ctx, s.db)
	if err != nil {
		return gateway, err
	}
	gateway.Active = gateway.PublicURL != "" && namedSiteContent(s.root, gatewaySiteName) != ""
	return gateway, nil
}

// SetGateway guarda o recurso Pangolin como entrada deste no e ativa o
// site do gateway (nginx -t + reload) antes de devolver: o recurso so
// deve passar a entregar aqui depois de o site existir.
func (s *Service) SetGateway(ctx context.Context, accountID string, resourceID int, publicURL string) error {
	normalized := normalizeGateway(publicURL)
	if normalized == "" {
		return fmt.Errorf("o recurso precisa de um endereço HTTPS público (%q)", publicURL)
	}
	settings, err := dns.HostDNSConfig(ctx, s.db)
	if err != nil {
		return err
	}
	if s.scope(settings).covers(gatewayHost(normalized)) {
		return fmt.Errorf("o endereço público %s está dentro da malha ou de um TLD local; escolha um recurso com domínio público", normalized)
	}
	if err := saveGateway(ctx, s.db, accountID, resourceID, normalized); err != nil {
		return err
	}
	return s.Reconcile(ctx)
}

// ClearGateway deixa de anunciar o gateway e remove o site.
func (s *Service) ClearGateway(ctx context.Context) error {
	if err := clearGateway(ctx, s.db); err != nil {
		return err
	}
	return s.Reconcile(ctx)
}

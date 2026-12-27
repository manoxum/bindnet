package storage

import (
	"context"
	"net/url"
	"strings"
)

// GatewayURL e o link publico (Pangolin) do gateway da malha deste no; ""
// quando ainda nao ha gateway configurado.
func (s *Service) GatewayURL(ctx context.Context) string {
	var raw string
	if err := s.DB.QueryRowContext(ctx, `SELECT public_url FROM mesh_gateway WHERE id = 1`).Scan(&raw); err != nil {
		return ""
	}
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return ""
	}
	return "https://" + u.Host
}

// PublicURL monta o link pelo gateway (/_bindnet/files/<caminho>) de um item
// marcado como publico; "" se nao for publico ou nao houver gateway.
func (s *Service) PublicURL(ctx context.Context, path string, enabled bool) string {
	if !enabled || strings.HasSuffix(path, "/") {
		return ""
	}
	base := s.GatewayURL(ctx)
	if base == "" {
		return ""
	}
	return base + "/_bindnet/files/" + path
}

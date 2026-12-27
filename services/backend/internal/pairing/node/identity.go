package node

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"

	"bindnet/backend/internal/dns"
	"bindnet/backend/internal/pairing/netaddr"
	"bindnet/backend/internal/pairing/protocol"
	"bindnet/backend/internal/platform/config"
)

func (s *Node) Identity(ctx context.Context) (protocol.Identity, error) {
	identity := protocol.Identity{CA: s.CAPEM, DiscoverPort: config.Getenv("DISCOVER_PORT", "8531")}
	if err := s.DB.QueryRowContext(ctx, `SELECT fingerprint FROM discover_node_identity WHERE id = 1`).Scan(&identity.Fingerprint); err != nil {
		return identity, fmt.Errorf("identidade deste Bindnet ainda não criada pelo dns-provider: %w", err)
	}
	settings, err := dns.HostDNSConfig(ctx, s.DB)
	if err != nil {
		return identity, err
	}
	identity.Visible = settings[dns.KeyVisible] != "false"
	identity.NodeName = strings.TrimSpace(settings[dns.KeyNodeName])
	if identity.NodeName == "" {
		identity.NodeName, _ = os.Hostname()
	}
	err = s.DB.QueryRowContext(ctx, `SELECT public_url FROM mesh_gateway WHERE id = 1`).Scan(&identity.Gateway)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return identity, err
	}
	identity.Gateway = netaddr.NormalizeGateway(identity.Gateway)
	return identity, nil
}

// PublicIdentity responde so com o que ja e publico na descoberta (nome e
// fingerprint): serve ao outro lado para confirmar quem esta num canal antes
// de dar um emparelhamento por terminado.
func (s *Node) PublicIdentity(ctx context.Context) (protocol.IdentityMessage, bool) {
	me, err := s.Identity(ctx)
	return protocol.IdentityMessage{Fingerprint: me.Fingerprint, NodeName: me.NodeName}, err == nil
}

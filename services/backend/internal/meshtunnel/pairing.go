package meshtunnel

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"bindnet/backend/internal/meshtunnel/tunnels"
	"bindnet/backend/internal/pairing"
)

// SetPairings liga os emparelhamentos: so ganham tunel os nomes que um
// Bindnet emparelhado (ativo e dentro da validade) oferece a este no.
func (s *Service) SetPairings(p *pairing.Service) {
	s.pairings = p
	p.SetCatalog(s.Catalog)
}

// peerCAPath e o caminho (no nginx) da CA do outro no de um emparelhamento.
func peerCAPath(id string) string {
	return "/etc/nginx/ssl/bindnet-peer-" + id + "/ca.crt"
}

// withPairings filtra os tuneis pelos emparelhamentos ativos e junta a cada
// um o token e a CA do dono. Sem servico de emparelhamento, nenhum tunel.
func (s *Service) withPairings(ctx context.Context, candidates []tunnels.Tunnel, routes []tunnels.RemoteRoute) ([]tunnels.Tunnel, error) {
	if s.pairings == nil {
		return nil, nil
	}
	live, err := s.pairings.Live(ctx)
	if err != nil {
		return nil, err
	}
	byFingerprint := map[string]pairing.Pairing{}
	for _, p := range live {
		if p.PeerOfferEnabled {
			byFingerprint[p.PeerFingerprint] = p
		}
	}
	owners := map[string]string{}
	for _, route := range routes {
		owners[route.Domain] = route.OwnerFP
	}
	var result []tunnels.Tunnel
	for _, tunnel := range candidates {
		p, ok := byFingerprint[owners[tunnel.Domain]]
		if !ok {
			continue
		}
		var names []string
		for _, name := range tunnel.Names {
			if pairing.PeerOffers(p, name) {
				names = append(names, name)
			}
		}
		if len(names) == 0 {
			continue
		}
		tunnel.Names, tunnel.Pairing, tunnel.Token = names, p.ID, pairing.Token(p.ID, p.SharedKey)
		if p.PeerCA != "" {
			if err := s.writePeerCA(p.ID, p.PeerCA); err != nil {
				return nil, err
			}
			tunnel.PeerCA = peerCAPath(p.ID)
		}
		result = append(result, tunnel)
	}
	return result, nil
}

// writePeerCA grava a CA do outro no no volume do nginx (so se mudou).
func (s *Service) writePeerCA(id, pem string) error {
	dir := filepath.Join(s.root, "ssl", "bindnet-peer-"+id)
	path := filepath.Join(dir, "ca.crt")
	if current, err := os.ReadFile(path); err == nil && string(current) == pem {
		return nil
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("falha ao gravar a CA do Bindnet emparelhado: %w", err)
	}
	return os.WriteFile(path, []byte(pem), 0644)
}

package store

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"bindnet/dns-provider/internal/core"
)

// LoadPairings le os emparelhamentos ativos (mesh_pairings, escrita pelo
// backend), com a validade efetiva (a menor dos dois lados). Sem a tabela
// (migracao ainda nao aplicada) devolve vazio.
func LoadPairings(ctx context.Context, db *sql.DB) ([]core.Pairing, error) {
	rows, err := db.QueryContext(ctx, `SELECT id::text, peer_fingerprint,
	COALESCE(array_to_string(channels, ','), ''), peer_gateway, shared_key,
	offer_enabled, COALESCE(array_to_string(offer_services, ','), ''),
	peer_offer_enabled, COALESCE(array_to_string(peer_offer_services, ','), ''),
	LEAST(expires_at, peer_expires_at)
FROM mesh_pairings WHERE state = 'active' AND shared_key <> ''`)
	if err != nil {
		if strings.Contains(err.Error(), "mesh_pairings") && strings.Contains(err.Error(), "does not exist") {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()
	var pairings []core.Pairing
	for rows.Next() {
		var p core.Pairing
		var channels, gateway, offer, peerOffer string
		var expires sql.NullTime
		if err := rows.Scan(&p.ID, &p.PeerFingerprint, &channels, &gateway, &p.SharedKey, &p.OfferEnabled, &offer,
			&p.PeerOfferEnabled, &peerOffer, &expires); err != nil {
			return nil, err
		}
		p.Channels = splitNonEmpty(channels)
		if gateway != "" {
			p.Channels = append(p.Channels, gateway)
		}
		p.OfferServices, p.PeerOfferServices = splitNonEmpty(offer), splitNonEmpty(peerOffer)
		if expires.Valid {
			at := expires.Time
			p.ExpiresAt = &at
		}
		if p.Live(time.Now()) {
			pairings = append(pairings, p)
		}
	}
	return pairings, rows.Err()
}

func splitNonEmpty(value string) []string {
	if value == "" {
		return nil
	}
	return strings.Split(value, ",")
}

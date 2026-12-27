package store

import (
	"context"
	"database/sql"
	"strings"

	"bindnet/backend/internal/pairing/model"
)

func joinList(values []string) string { return strings.Join(values, ",") }

// savePairing grava o emparelhamento inteiro (insere ou substitui).
func Save(ctx context.Context, db *sql.DB, p model.Pairing) error {
	_, err := db.ExecContext(ctx, `INSERT INTO mesh_pairings (id, role, state, peer_fingerprint, peer_name, channels,
	peer_gateway, peer_ca, private_key, public_key, peer_public_key, shared_key, offer_enabled, offer_services,
	peer_offer_enabled, peer_offer_services, expires_at, peer_expires_at, last_contact_at, last_error, manual_channels, offer_reshare_services, peer_offer_reshare_services, mobile, mobile_accept, offer_all, offer_expires_at, updated_at)
VALUES ($1::uuid, $2, $3, $4, $5, COALESCE(string_to_array(NULLIF($6, ''), ','), '{}'), $7, $8, $9, $10, $11, $12, $13,
	COALESCE(string_to_array(NULLIF($14, ''), ','), '{}'), $15, COALESCE(string_to_array(NULLIF($16, ''), ','), '{}'),
	$17, $18, $19, $20, COALESCE(string_to_array(NULLIF($21, ''), ','), '{}'), COALESCE(string_to_array(NULLIF($22, ''), ','), '{}'),
	COALESCE(string_to_array(NULLIF($23, ''), ','), '{}'), $24, $25, $26, $27, CURRENT_TIMESTAMP)
ON CONFLICT (id) DO UPDATE SET role = EXCLUDED.role, state = EXCLUDED.state, peer_fingerprint = EXCLUDED.peer_fingerprint,
	peer_name = EXCLUDED.peer_name, channels = EXCLUDED.channels, peer_gateway = EXCLUDED.peer_gateway,
	peer_ca = EXCLUDED.peer_ca, private_key = EXCLUDED.private_key, public_key = EXCLUDED.public_key,
	peer_public_key = EXCLUDED.peer_public_key, shared_key = EXCLUDED.shared_key, offer_enabled = EXCLUDED.offer_enabled,
	offer_services = EXCLUDED.offer_services, peer_offer_enabled = EXCLUDED.peer_offer_enabled,
	peer_offer_services = EXCLUDED.peer_offer_services, expires_at = EXCLUDED.expires_at,
	peer_expires_at = EXCLUDED.peer_expires_at, last_contact_at = EXCLUDED.last_contact_at,
	last_error = EXCLUDED.last_error, manual_channels = EXCLUDED.manual_channels,
	offer_reshare_services = EXCLUDED.offer_reshare_services, peer_offer_reshare_services = EXCLUDED.peer_offer_reshare_services,
	mobile = EXCLUDED.mobile, mobile_accept = EXCLUDED.mobile_accept, offer_all = EXCLUDED.offer_all, offer_expires_at = EXCLUDED.offer_expires_at, updated_at = CURRENT_TIMESTAMP`,
		p.ID, p.Role, p.State, p.PeerFingerprint, p.PeerName, joinList(p.Channels), p.PeerGateway, p.PeerCA,
		p.PrivateKey, p.PublicKey, p.PeerPublicKey, p.SharedKey, p.OfferEnabled, joinList(p.OfferServices),
		p.PeerOfferEnabled, joinList(p.PeerOfferServices), p.ExpiresAt, p.PeerExpiresAt, p.LastContactAt, p.LastError, joinList(p.ManualChannels), joinList(p.OfferReshare), joinList(p.PeerOfferReshare), p.Mobile, p.MobileAccept, p.OfferAll, p.OfferExpiresAt)
	return err
}

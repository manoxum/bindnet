package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"bindnet/backend/internal/pairing/model"
)

const pairingColumns = `id, role, state, peer_fingerprint, peer_name, COALESCE(array_to_string(channels, ','), ''),
	peer_gateway, peer_ca, private_key, public_key, peer_public_key, shared_key,
	offer_enabled, COALESCE(array_to_string(offer_services, ','), ''), peer_offer_enabled,
	COALESCE(array_to_string(peer_offer_services, ','), ''), expires_at, peer_expires_at,
	last_contact_at, last_error, created_at, updated_at, COALESCE(array_to_string(manual_channels, ','), ''),
	COALESCE(array_to_string(offer_reshare_services, ','), ''), COALESCE(array_to_string(peer_offer_reshare_services, ','), ''),
	mobile, mobile_accept, offer_all, offer_expires_at`

func splitList(value string) []string {
	if value == "" {
		return []string{}
	}
	return strings.Split(value, ",")
}

type scanner interface{ Scan(...any) error }

func scanPairing(row scanner) (model.Pairing, error) {
	var p model.Pairing
	var channels, offer, peerOffer, manual, reshare, peerReshare string
	err := row.Scan(&p.ID, &p.Role, &p.State, &p.PeerFingerprint, &p.PeerName, &channels, &p.PeerGateway, &p.PeerCA,
		&p.PrivateKey, &p.PublicKey, &p.PeerPublicKey, &p.SharedKey, &p.OfferEnabled, &offer, &p.PeerOfferEnabled,
		&peerOffer, &p.ExpiresAt, &p.PeerExpiresAt, &p.LastContactAt, &p.LastError, &p.CreatedAt, &p.UpdatedAt, &manual, &reshare, &peerReshare, &p.Mobile, &p.MobileAccept, &p.OfferAll, &p.OfferExpiresAt)
	p.Channels, p.OfferServices, p.PeerOfferServices = splitList(channels), splitList(offer), splitList(peerOffer)
	p.ManualChannels = splitList(manual)
	p.OfferReshare, p.PeerOfferReshare = splitList(reshare), splitList(peerReshare)
	p.ExpireOffer(time.Now())
	return p, err
}

func List(ctx context.Context, db *sql.DB) ([]model.Pairing, error) {
	rows, err := db.QueryContext(ctx, `SELECT `+pairingColumns+` FROM mesh_pairings ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	pairings := []model.Pairing{}
	for rows.Next() {
		p, err := scanPairing(rows)
		if err != nil {
			return nil, err
		}
		pairings = append(pairings, p)
	}
	return pairings, rows.Err()
}

func Get(ctx context.Context, db *sql.DB, id string) (model.Pairing, error) {
	p, err := scanPairing(db.QueryRowContext(ctx, `SELECT `+pairingColumns+` FROM mesh_pairings WHERE id = $1::uuid`, id))
	if errors.Is(err, sql.ErrNoRows) || (err != nil && strings.Contains(err.Error(), "invalid input syntax for type uuid")) {
		return p, model.ErrNotFound
	}
	return p, err
}

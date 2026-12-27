package pairing

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

const pairingColumns = `id, role, state, peer_fingerprint, peer_name, COALESCE(array_to_string(channels, ','), ''),
	peer_gateway, peer_ca, private_key, public_key, peer_public_key, shared_key,
	offer_enabled, COALESCE(array_to_string(offer_services, ','), ''), peer_offer_enabled,
	COALESCE(array_to_string(peer_offer_services, ','), ''), expires_at, peer_expires_at,
	last_contact_at, last_error, created_at, updated_at, COALESCE(array_to_string(manual_channels, ','), ''),
	COALESCE(array_to_string(offer_reshare_services, ','), ''), COALESCE(array_to_string(peer_offer_reshare_services, ','), ''),
	mobile, mobile_accept, offer_all, offer_expires_at`

// ErrNotFound indica emparelhamento inexistente.
var ErrNotFound = errors.New("emparelhamento não encontrado")

func splitList(value string) []string {
	if value == "" {
		return []string{}
	}
	return strings.Split(value, ",")
}

type scanner interface{ Scan(...any) error }

func scanPairing(row scanner) (Pairing, error) {
	var p Pairing
	var channels, offer, peerOffer, manual, reshare, peerReshare string
	err := row.Scan(&p.ID, &p.Role, &p.State, &p.PeerFingerprint, &p.PeerName, &channels, &p.PeerGateway, &p.PeerCA,
		&p.PrivateKey, &p.PublicKey, &p.PeerPublicKey, &p.SharedKey, &p.OfferEnabled, &offer, &p.PeerOfferEnabled,
		&peerOffer, &p.ExpiresAt, &p.PeerExpiresAt, &p.LastContactAt, &p.LastError, &p.CreatedAt, &p.UpdatedAt, &manual, &reshare, &peerReshare, &p.Mobile, &p.MobileAccept, &p.OfferAll, &p.OfferExpiresAt)
	p.Channels, p.OfferServices, p.PeerOfferServices = splitList(channels), splitList(offer), splitList(peerOffer)
	p.ManualChannels = splitList(manual)
	p.OfferReshare, p.PeerOfferReshare = splitList(reshare), splitList(peerReshare)
	p.expireOffer(time.Now())
	return p, err
}

func listPairings(ctx context.Context, db *sql.DB) ([]Pairing, error) {
	rows, err := db.QueryContext(ctx, `SELECT `+pairingColumns+` FROM mesh_pairings ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	pairings := []Pairing{}
	for rows.Next() {
		p, err := scanPairing(rows)
		if err != nil {
			return nil, err
		}
		pairings = append(pairings, p)
	}
	return pairings, rows.Err()
}

func getPairing(ctx context.Context, db *sql.DB, id string) (Pairing, error) {
	p, err := scanPairing(db.QueryRowContext(ctx, `SELECT `+pairingColumns+` FROM mesh_pairings WHERE id = $1::uuid`, id))
	if errors.Is(err, sql.ErrNoRows) || (err != nil && strings.Contains(err.Error(), "invalid input syntax for type uuid")) {
		return p, ErrNotFound
	}
	return p, err
}

func joinList(values []string) string { return strings.Join(values, ",") }

// savePairing grava o emparelhamento inteiro (insere ou substitui).
func savePairing(ctx context.Context, db *sql.DB, p Pairing) error {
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

// setState muda so o estado (e o erro), sem tocar no resto.
func setState(ctx context.Context, db *sql.DB, id, state, lastError string) error {
	_, err := db.ExecContext(ctx, `UPDATE mesh_pairings SET state = $2, last_error = $3, updated_at = CURRENT_TIMESTAMP WHERE id = $1::uuid`, id, state, lastError)
	return err
}

func deletePairing(ctx context.Context, db *sql.DB, id string) error {
	_, err := db.ExecContext(ctx, `DELETE FROM mesh_pairings WHERE id = $1::uuid`, id)
	return err
}

func countPendingIn(ctx context.Context, db *sql.DB) (int, error) {
	var count int
	err := db.QueryRowContext(ctx, `SELECT count(*) FROM mesh_pairings WHERE state = $1`, StatePendingIn).Scan(&count)
	return count, err
}

// supersedePending remove os registos antigos do mesmo no que ja nao valem
// (pendentes, recusados, cancelados ou revogados): um pedido novo do mesmo
// fingerprint substitui-os, para o no nao aparecer duas vezes na lista. O
// emparelhamento ativo nunca e tocado.
func supersedePending(ctx context.Context, db *sql.DB, fingerprint string) error {
	_, err := db.ExecContext(ctx, `DELETE FROM mesh_pairings WHERE peer_fingerprint = $1 AND state <> $2`, fingerprint, StateActive)
	return err
}

// dropStale apaga os outros registos inativos do mesmo no quando um
// emparelhamento passa a ativo (ex.: um recusado antigo que sobrou).
func dropStale(ctx context.Context, db *sql.DB, fingerprint, keepID string) {
	_, _ = db.ExecContext(ctx, `DELETE FROM mesh_pairings WHERE peer_fingerprint = $1 AND id <> $2::uuid AND state <> $3`, fingerprint, keepID, StateActive)
}

func touchContact(ctx context.Context, db *sql.DB, id string, contactErr error) {
	if contactErr != nil {
		_, _ = db.ExecContext(ctx, `UPDATE mesh_pairings SET last_error = $2 WHERE id = $1::uuid`, id, contactErr.Error())
		return
	}
	_, _ = db.ExecContext(ctx, `UPDATE mesh_pairings SET last_error = '', last_contact_at = $2 WHERE id = $1::uuid`, id, time.Now())
}

package records

import (
	"context"
	"database/sql"
	"errors"
)

func GetPeer(ctx context.Context, db *sql.DB, pairingID string) (SSHPeer, error) {
	item := SSHPeer{PairingID: pairingID, Target: DefaultTarget}
	err := db.QueryRowContext(ctx, `SELECT offer, trusted, target, forward_port, username, password_hash, host_user, start_dir FROM mesh_ssh_peers WHERE pairing_id = $1::uuid`, pairingID).
		Scan(&item.Offer, &item.Trusted, &item.Target, &item.ForwardPort, &item.Username, &item.PasswordHash, &item.HostUser, &item.StartDir)
	item.HasPassword = item.PasswordHash != ""
	if errors.Is(err, sql.ErrNoRows) {
		return item, nil
	}
	return item, err
}

func SavePeer(ctx context.Context, db *sql.DB, item SSHPeer) error {
	_, err := db.ExecContext(ctx, `INSERT INTO mesh_ssh_peers (pairing_id, offer, trusted, target, forward_port, username, password_hash, host_user, start_dir)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (pairing_id) DO UPDATE SET offer = $2, trusted = $3, target = $4, forward_port = $5,
			username = $6, password_hash = $7, host_user = $8, start_dir = $9, updated_at = CURRENT_TIMESTAMP`,
		item.PairingID, item.Offer, item.Trusted, item.Target, item.ForwardPort, item.Username, item.PasswordHash, item.HostUser, item.StartDir)
	return err
}

func ListPeers(ctx context.Context, db *sql.DB) ([]SSHPeer, error) {
	rows, err := db.QueryContext(ctx, `SELECT pairing_id::text, offer, trusted, target, forward_port, username, password_hash, host_user, start_dir FROM mesh_ssh_peers`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []SSHPeer{}
	for rows.Next() {
		var item SSHPeer
		if err := rows.Scan(&item.PairingID, &item.Offer, &item.Trusted, &item.Target, &item.ForwardPort, &item.Username, &item.PasswordHash, &item.HostUser, &item.StartDir); err != nil {
			return nil, err
		}
		item.HasPassword = item.PasswordHash != ""
		items = append(items, item)
	}
	return items, rows.Err()
}

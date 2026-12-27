package records

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

func InsertRequest(ctx context.Context, db *sql.DB, pairingID string) (int64, error) {
	var id int64
	err := db.QueryRowContext(ctx, `INSERT INTO mesh_ssh_requests (pairing_id) VALUES ($1::uuid) RETURNING id`, pairingID).Scan(&id)
	return id, err
}

func SetRequest(ctx context.Context, db *sql.DB, id int64, state, by string) {
	// Contexto proprio: o pedido HTTP pode ter acabado (cliente que desistiu).
	c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = db.ExecContext(c, `UPDATE mesh_ssh_requests SET state = $2, decided_by = CASE WHEN $3 <> '' THEN $3 ELSE decided_by END, decided_at = CURRENT_TIMESTAMP WHERE id = $1`, id, state, by)
}

// listSSHRequests devolve os pedidos recentes (pendentes primeiro).
func ListRequests(ctx context.Context, db *sql.DB) ([]SSHRequest, error) {
	rows, err := db.QueryContext(ctx, `SELECT r.id, r.pairing_id::text, COALESCE(p.peer_name, ''), r.state, r.decided_by, r.created_at, r.decided_at
		FROM mesh_ssh_requests r LEFT JOIN mesh_pairings p ON p.id = r.pairing_id
		ORDER BY (r.state = 'pending') DESC, r.created_at DESC LIMIT 50`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []SSHRequest{}
	for rows.Next() {
		var item SSHRequest
		if err := rows.Scan(&item.ID, &item.PairingID, &item.PeerName, &item.State, &item.DecidedBy, &item.CreatedAt, &item.DecidedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// expireStaleSSHRequests fecha pedidos que ficaram pendentes (backend reiniciado).
func ExpireStaleRequests(ctx context.Context, db *sql.DB) {
	_, _ = db.ExecContext(ctx, `UPDATE mesh_ssh_requests SET state = 'expired', decided_at = CURRENT_TIMESTAMP WHERE state IN ('pending', 'approved')`)
}

// Keys le (ou cria) as chaves do gateway deste Bindnet.
func Keys(ctx context.Context, db *sql.DB) (hostKey, clientKey string, err error) {
	err = db.QueryRowContext(ctx, `SELECT host_key, client_key FROM mesh_ssh_gateway WHERE id = 1`).Scan(&hostKey, &clientKey)
	if err == nil {
		return hostKey, clientKey, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", "", err
	}
	if hostKey, err = NewKeyPEM(); err != nil {
		return "", "", err
	}
	if clientKey, err = NewKeyPEM(); err != nil {
		return "", "", err
	}
	if _, err = db.ExecContext(ctx, `INSERT INTO mesh_ssh_gateway (id, host_key, client_key) VALUES (1, $1, $2) ON CONFLICT (id) DO NOTHING`, hostKey, clientKey); err != nil {
		return "", "", err
	}
	// Dois pedidos em simultaneo: vale o que ficou gravado.
	err = db.QueryRowContext(ctx, `SELECT host_key, client_key FROM mesh_ssh_gateway WHERE id = 1`).Scan(&hostKey, &clientKey)
	return hostKey, clientKey, err
}

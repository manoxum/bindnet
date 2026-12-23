package pairing

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// SSHPeer e a configuracao de SSH de um emparelhamento: o que ESTE no oferece
// ao outro (Offer, Trusted, Target) e a porta local que liga ao SSH do outro.
type SSHPeer struct {
	PairingID string `json:"pairingId"`
	// Offer: o outro pode pedir ligacoes ao SSH deste computador.
	Offer bool `json:"offer"`
	// Trusted: no de confianca, as ligacoes dele passam sem aprovacao.
	Trusted bool `json:"trusted"`
	// Target: onde esta o sshd deste computador (host:porta).
	Target string `json:"target"`
	// ForwardPort: porta local (127.0.0.1) que liga ao SSH do outro; 0 = fechada.
	ForwardPort int `json:"forwardPort"`
	// Listening: a porta local esta mesmo aberta agora.
	Listening bool `json:"listening"`
	// Conta dedicada do outro no neste gateway: Username entra no gateway SSH do
	// Bindnet; HostUser e StartDir dizem com que privilegios (utilizador do host e
	// pasta inicial) a sessao corre. A senha so existe em hash.
	Username     string `json:"username"`
	HostUser     string `json:"hostUser"`
	StartDir     string `json:"startDir"`
	HasPassword  bool   `json:"hasPassword"`
	PasswordHash string `json:"-"`
}

// SSHRequest e um pedido de ligacao SSH recebido do outro no.
type SSHRequest struct {
	ID        int64      `json:"id"`
	PairingID string     `json:"pairingId"`
	PeerName  string     `json:"peerName"`
	State     string     `json:"state"` // pending | approved | denied | expired | closed | failed
	DecidedBy string     `json:"decidedBy"`
	CreatedAt time.Time  `json:"createdAt"`
	DecidedAt *time.Time `json:"decidedAt,omitempty"`
}

const defaultSSHTarget = "10.91.0.1:22"

func getSSHPeer(ctx context.Context, db *sql.DB, pairingID string) (SSHPeer, error) {
	item := SSHPeer{PairingID: pairingID, Target: defaultSSHTarget}
	err := db.QueryRowContext(ctx, `SELECT offer, trusted, target, forward_port, username, password_hash, host_user, start_dir FROM mesh_ssh_peers WHERE pairing_id = $1::uuid`, pairingID).
		Scan(&item.Offer, &item.Trusted, &item.Target, &item.ForwardPort, &item.Username, &item.PasswordHash, &item.HostUser, &item.StartDir)
	item.HasPassword = item.PasswordHash != ""
	if errors.Is(err, sql.ErrNoRows) {
		return item, nil
	}
	return item, err
}

func saveSSHPeer(ctx context.Context, db *sql.DB, item SSHPeer) error {
	_, err := db.ExecContext(ctx, `INSERT INTO mesh_ssh_peers (pairing_id, offer, trusted, target, forward_port, username, password_hash, host_user, start_dir)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (pairing_id) DO UPDATE SET offer = $2, trusted = $3, target = $4, forward_port = $5,
			username = $6, password_hash = $7, host_user = $8, start_dir = $9, updated_at = CURRENT_TIMESTAMP`,
		item.PairingID, item.Offer, item.Trusted, item.Target, item.ForwardPort, item.Username, item.PasswordHash, item.HostUser, item.StartDir)
	return err
}

func listSSHPeers(ctx context.Context, db *sql.DB) ([]SSHPeer, error) {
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

func insertSSHRequest(ctx context.Context, db *sql.DB, pairingID string) (int64, error) {
	var id int64
	err := db.QueryRowContext(ctx, `INSERT INTO mesh_ssh_requests (pairing_id) VALUES ($1::uuid) RETURNING id`, pairingID).Scan(&id)
	return id, err
}

func setSSHRequest(ctx context.Context, db *sql.DB, id int64, state, by string) {
	// Contexto proprio: o pedido HTTP pode ter acabado (cliente que desistiu).
	c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _ = db.ExecContext(c, `UPDATE mesh_ssh_requests SET state = $2, decided_by = CASE WHEN $3 <> '' THEN $3 ELSE decided_by END, decided_at = CURRENT_TIMESTAMP WHERE id = $1`, id, state, by)
}

// listSSHRequests devolve os pedidos recentes (pendentes primeiro).
func listSSHRequests(ctx context.Context, db *sql.DB) ([]SSHRequest, error) {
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
func expireStaleSSHRequests(ctx context.Context, db *sql.DB) {
	_, _ = db.ExecContext(ctx, `UPDATE mesh_ssh_requests SET state = 'expired', decided_at = CURRENT_TIMESTAMP WHERE state IN ('pending', 'approved')`)
}

// sshKeys le (ou cria) as chaves do gateway deste Bindnet.
func sshKeys(ctx context.Context, db *sql.DB) (hostKey, clientKey string, err error) {
	err = db.QueryRowContext(ctx, `SELECT host_key, client_key FROM mesh_ssh_gateway WHERE id = 1`).Scan(&hostKey, &clientKey)
	if err == nil {
		return hostKey, clientKey, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", "", err
	}
	if hostKey, err = newSSHKeyPEM(); err != nil {
		return "", "", err
	}
	if clientKey, err = newSSHKeyPEM(); err != nil {
		return "", "", err
	}
	if _, err = db.ExecContext(ctx, `INSERT INTO mesh_ssh_gateway (id, host_key, client_key) VALUES (1, $1, $2) ON CONFLICT (id) DO NOTHING`, hostKey, clientKey); err != nil {
		return "", "", err
	}
	// Dois pedidos em simultaneo: vale o que ficou gravado.
	err = db.QueryRowContext(ctx, `SELECT host_key, client_key FROM mesh_ssh_gateway WHERE id = 1`).Scan(&hostKey, &clientKey)
	return hostKey, clientKey, err
}

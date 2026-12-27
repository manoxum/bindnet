package remotecontrol

// Senha de acesso: cada no pode ter a sua, e quem a der fica com o controle sem
// ninguem ter de aceitar. Pela rede so passa uma prova ligada ao pedido; aqui
// guarda-se a chave derivada, nunca a senha.

import (
	"context"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"net/http"
	"time"
	"unicode/utf8"

	"bindnet/backend/internal/pairing"
)

const (
	minPassword = 8
	maxPassword = 128
	// Caro de proposito: quem escute a rede local tem de o pagar por tentativa.
	passwordRounds = 200_000
	maxFailures    = 5
	lockFor        = 15 * time.Minute
)

// accessKey e o app Android (PairingClient) tem de fazer a mesma conta.
func accessKey(password, pairingID string) []byte {
	key, err := pbkdf2.Key(sha256.New, password, []byte("bindnet-remote-password:"+pairingID), passwordRounds, sha256.Size)
	if err != nil {
		panic(err) // so com parametros impossiveis
	}
	return key
}

func proofOf(key []byte, grantID string) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("bindnet-remote-proof:" + grantID))
	return hex.EncodeToString(mac.Sum(nil))
}

// SetPassword define a senha com que este no passa a controlar este computador;
// screen diz se com ela tambem ve o ecra. Senha vazia retira-a.
func (s *Service) SetPassword(ctx context.Context, id, password string, screen bool) (Node, error) {
	e, err := s.find(ctx, id)
	if err != nil {
		return Node{}, err
	}
	if password == "" {
		_, err = s.db.ExecContext(ctx, `DELETE FROM mesh_remote_password WHERE pairing_id = $1::uuid`, id)
	} else {
		if size := utf8.RuneCountInString(password); size < minPassword || size > maxPassword {
			return Node{}, errors.New("a senha precisa de 8 a 128 caracteres")
		}
		_, err = s.db.ExecContext(ctx, `
			INSERT INTO mesh_remote_password (pairing_id, access_key, screen, failures, locked_until, updated_at)
			VALUES ($1::uuid, $2, $3, 0, NULL, CURRENT_TIMESTAMP)
			ON CONFLICT (pairing_id) DO UPDATE SET access_key = EXCLUDED.access_key, screen = EXCLUDED.screen, password_id = NULL,
				failures = 0, locked_until = NULL, updated_at = CURRENT_TIMESTAMP`,
			id, hex.EncodeToString(accessKey(password, id)), screen)
	}
	if err != nil {
		return Node{}, err
	}
	s.wake()
	node := newNode(e.pairing, e.grant, time.Now())
	node.Password, node.PasswordScreen = password != "", password != "" && screen
	return node, nil
}

type nodePassword struct {
	id     string
	screen bool
}

// passwords devolve a senha de cada no que tem uma.
func passwords(ctx context.Context, db *sql.DB) (map[string]nodePassword, error) {
	rows, err := db.QueryContext(ctx, `SELECT pairing_id::text, screen, COALESCE(password_id::text, '') FROM mesh_remote_password`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	all := map[string]nodePassword{}
	for rows.Next() {
		var id string
		var found nodePassword
		if err := rows.Scan(&id, &found.screen, &found.id); err != nil {
			return nil, err
		}
		all[id] = found
	}
	return all, rows.Err()
}

// checkPassword confere a prova de um pedido e devolve se inclui o ecra.
func (s *Service) checkPassword(ctx context.Context, p pairing.Pairing, grantID, proof string) (bool, error) {
	s.saving.Lock()
	defer s.saving.Unlock()
	var stored string
	var screen bool
	var failures int
	var locked sql.NullTime
	err := s.db.QueryRowContext(ctx, `SELECT access_key, screen, failures, locked_until FROM mesh_remote_password
		WHERE pairing_id = $1::uuid`, p.ID).Scan(&stored, &screen, &failures, &locked)
	if errors.Is(err, sql.ErrNoRows) {
		return false, refusal{http.StatusForbidden, "este computador não definiu uma senha para este nó; peça sem senha"}
	}
	if err != nil {
		return false, err
	}
	if locked.Valid && time.Now().Before(locked.Time) {
		return false, refusal{http.StatusTooManyRequests, "demasiadas senhas erradas; tente daqui a 15 minutos"}
	}
	key, err := hex.DecodeString(stored)
	if err != nil {
		return false, err
	}
	right := hmac.Equal([]byte(proofOf(key, grantID)), []byte(proof))
	var until any
	if right {
		failures = 0
	} else if failures++; failures >= maxFailures {
		failures, until = 0, time.Now().Add(lockFor)
		s.peers.Notify("Senha de acesso remoto bloqueada", p.PeerName+" errou a senha "+"várias vezes.", true)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE mesh_remote_password SET failures = $2, locked_until = $3
		WHERE pairing_id = $1::uuid`, p.ID, failures, until); err != nil {
		return false, err
	}
	if !right {
		return false, refusal{http.StatusForbidden, "senha errada"}
	}
	return screen, nil
}

// Package mobilevpn da internet pela VPN do servidor a um celular emparelhado:
// o celular pede, o dono decide no painel, e o trafego segue por um canal
// assinado ate ao vpn-egress, que o poe num tunel do pool.
package mobilevpn

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"bindnet/backend/internal/vpn"
)

// Estados da permissao, decidida pelo dono no painel.
const (
	StateNone      = "none"
	StateRequested = "requested"
	StateAllowed   = "allowed"
	StateDenied    = "denied"
)

// Grant e a permissao de VPN de um celular. Sem Policy, e o celular que
// escolhe o pais (Country vazio = automatico).
type Grant struct {
	PairingID   string      `json:"pairingId"`
	State       string      `json:"state"`
	Policy      *vpn.Policy `json:"policy"`
	Country     string      `json:"country"`
	RequestedAt *time.Time  `json:"requestedAt,omitempty"`
	DecidedAt   *time.Time  `json:"decidedAt,omitempty"`
	// Connected: ha agora um canal aberto (so na resposta ao painel).
	Connected bool `json:"connected"`
}

func loadGrant(ctx context.Context, db *sql.DB, id string) (Grant, error) {
	grant := Grant{PairingID: id, State: StateNone}
	var policy string
	err := db.QueryRowContext(ctx, `SELECT state, policy, country, requested_at, decided_at FROM mesh_mobile_vpn WHERE pairing_id = $1::uuid`, id).
		Scan(&grant.State, &policy, &grant.Country, &grant.RequestedAt, &grant.DecidedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return grant, nil
	}
	if err == nil && policy != "" {
		grant.Policy = &vpn.Policy{}
		err = json.Unmarshal([]byte(policy), grant.Policy)
	}
	return grant, err
}

func saveGrant(ctx context.Context, db *sql.DB, grant Grant) error {
	policy := ""
	if grant.Policy != nil {
		raw, err := json.Marshal(grant.Policy)
		if err != nil {
			return err
		}
		policy = string(raw)
	}
	_, err := db.ExecContext(ctx, `
		INSERT INTO mesh_mobile_vpn (pairing_id, state, policy, country, requested_at, decided_at, updated_at)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, CURRENT_TIMESTAMP)
		ON CONFLICT (pairing_id) DO UPDATE SET state = EXCLUDED.state, policy = EXCLUDED.policy, country = EXCLUDED.country,
			requested_at = EXCLUDED.requested_at, decided_at = EXCLUDED.decided_at, updated_at = CURRENT_TIMESTAMP`,
		grant.PairingID, grant.State, policy, grant.Country, grant.RequestedAt, grant.DecidedAt)
	return err
}

// egressPolicy traduz a permissao na politica que o vpn-egress entende.
func egressPolicy(ctx context.Context, db *sql.DB, grant Grant) (vpn.Policy, error) {
	switch {
	case grant.Policy == nil && grant.Country == "":
		return vpn.Policy{Mode: "automatic"}, nil
	case grant.Policy == nil:
		return vpn.Policy{Mode: "countries", Countries: []string{grant.Country}}, nil
	case grant.Policy.Mode != "dynamic":
		return *grant.Policy, nil
	}
	index, _, err := vpn.ListDynamic(ctx, db)
	if err != nil {
		return vpn.Policy{}, err
	}
	profile, ok := index[grant.Policy.DynamicID]
	if !ok {
		return vpn.Policy{}, errors.New("o perfil dinâmico escolhido para este celular já não existe")
	}
	return profile.Resolve(), nil
}

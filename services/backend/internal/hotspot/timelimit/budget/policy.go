package budget

import (
	"database/sql"
	"time"

	"bindnet/backend/internal/hotspot/optional"
	"bindnet/backend/internal/hotspot/store/limitstore"
	"bindnet/backend/internal/hotspot/store/profilestore"
)

// PolicyFromProfile extrai a politica de tempo de um perfil no formato
// do request de config (mode default 'budget' quando o perfil nao
// definiu).
func PolicyFromProfile(profile profilestore.Profile) Policy {
	mode := limitstore.TimeModeBudget
	if profile.TimeMode != nil {
		mode = *profile.TimeMode
	}
	return Policy{
		Mode:            &mode,
		RechargeSeconds: profile.TimeRechargeSeconds,
		RechargePeriod:  profile.TimeRechargePeriod,
		PlafondSeconds:  profile.TimePlafondSeconds,
		DeadlineAt:      profile.TimeDeadlineAt,
	}
}

func PolicyMatches(t Account, policy Policy) bool {
	return (policy.Mode == nil || t.Mode == *policy.Mode) &&
		optional.EqualInt64(t.RechargeSeconds, policy.RechargeSeconds) &&
		optional.EqualString(t.RechargePeriod, policy.RechargePeriod) &&
		optional.EqualInt64(t.PlafondSeconds, policy.PlafondSeconds) &&
		optional.EqualTime(t.DeadlineAt, policy.DeadlineAt)
}

// ApplyPolicy grava so as colunas de politica vindas do perfil
// (nunca configured, balance_seconds ou blocked_by_time) - usada por
// timelimit.SyncFromProfile quando o perfil vinculado e do tipo time.
func ApplyPolicy(db *sql.DB, mac string, policy Policy) (Account, error) {
	existingPeriod, err := getDeviceTimePeriod(db, mac)
	if err != nil {
		return Account{}, err
	}
	existingNext, err := getDeviceTimeNextRechargeAt(db, mac)
	if err != nil {
		return Account{}, err
	}
	nextRechargeAt := computeNextTimeRechargeAt(existingPeriod, existingNext, policy.RechargePeriod)

	return ScanAccount(db.QueryRow(`
		UPDATE hotspot_device_time
		SET mode = COALESCE($2, mode),
		    recharge_seconds = $3, recharge_period = $4, plafond_seconds = $5,
		    deadline_at = $6, next_recharge_at = $7, updated_at = CURRENT_TIMESTAMP
		WHERE mac_address = $1
		RETURNING `+AccountColumns,
		mac, policy.Mode, policy.RechargeSeconds, policy.RechargePeriod, policy.PlafondSeconds,
		policy.DeadlineAt, nextRechargeAt))
}

// Policy configura a politica de tempo (modo/recarga/
// plafond/deadline), nunca o saldo em si - marca configured=true (para
// de herdar do perfil, ver timelimit.SyncFromProfile).
type Policy struct {
	Mode            *string    `json:"mode"`
	RechargeSeconds *int64     `json:"rechargeSeconds"`
	RechargePeriod  *string    `json:"rechargePeriod"`
	PlafondSeconds  *int64     `json:"plafondSeconds"`
	DeadlineAt      *time.Time `json:"deadlineAt"`
}

// SavePolicy grava a politica de tempo definida a mao pelo
// admin - marca configured=true (o device para de herdar do perfil, ver
// timelimit.SyncFromProfile). Mode default 'budget' quando nao informado
// na primeira configuracao.
func SavePolicy(db *sql.DB, mac string, req Policy) error {
	if _, err := EnsureAccount(db, mac); err != nil {
		return err
	}
	existingPeriod, err := getDeviceTimePeriod(db, mac)
	if err != nil {
		return err
	}
	existingNext, err := getDeviceTimeNextRechargeAt(db, mac)
	if err != nil {
		return err
	}
	nextRechargeAt := computeNextTimeRechargeAt(existingPeriod, existingNext, req.RechargePeriod)

	_, err = db.Exec(`
		UPDATE hotspot_device_time
		SET mode = COALESCE($2, mode),
		    recharge_seconds = $3,
		    recharge_period = $4,
		    plafond_seconds = $5,
		    deadline_at = $6,
		    next_recharge_at = $7,
		    configured = true,
		    updated_at = CURRENT_TIMESTAMP
		WHERE mac_address = $1
	`, mac, req.Mode, req.RechargeSeconds, req.RechargePeriod, req.PlafondSeconds, req.DeadlineAt, nextRechargeAt)
	return err
}

package ledger

import (
	"database/sql"
	"time"

	"bindnet/backend/internal/hotspot/optional"
)

// Policy configura so a politica de recarga
// (nunca "enabled" - isso e derivado do limitstore.LimitType efetivo do
// dispositivo, ver credit.NewResponse e credit.ReconcileDevice).
type Policy struct {
	RechargeAmountBytes *int64  `json:"rechargeAmountBytes"`
	RechargePeriod      *string `json:"rechargePeriod"`
	PlafondBytes        *int64  `json:"plafondBytes"`
}

// computeNextRechargeAt decide o proximo agendamento de recarga
// periodica: mantem o relogio atual quando o periodo nao mudou (so
// trocar o valor da recarga ou o plafond nao reinicia o relogio), e so
// ancora um novo relogio a partir de agora quando o periodo muda ou
// nunca existiu. Reusada por SavePolicy (config manual do
// admin) e por ApplyPolicy (credit/ledger/policy.go, config
// vinda do perfil).
func computeNextRechargeAt(existingPeriod *string, existingNext *time.Time, newPeriod *string) *time.Time {
	switch {
	case newPeriod == nil:
		return nil
	case existingPeriod == nil || *existingPeriod != *newPeriod:
		next := time.Now().Add(periodDuration(*newPeriod))
		return &next
	default:
		return existingNext
	}
}

// SavePolicy grava a config de recarga definida a mao
// pelo admin - marca configured=true, o que faz o dispositivo parar de
// herdar politica de credito do perfil vinculado (ver
// credit.SyncFromProfile).
func SavePolicy(db *sql.DB, mac string, req Policy) error {
	existingPeriod, _, err := getDeviceCreditPeriod(db, mac)
	if err != nil {
		return err
	}
	existingNext, err := getDeviceNextRechargeAt(db, mac)
	if err != nil {
		return err
	}
	nextRechargeAt := computeNextRechargeAt(existingPeriod, existingNext, req.RechargePeriod)

	_, err = db.Exec(`
		INSERT INTO hotspot_device_credit (mac_address, recharge_amount_bytes, recharge_period, plafond_bytes, next_recharge_at, configured, updated_at)
		VALUES ($1, $2, $3, $4, $5, true, CURRENT_TIMESTAMP)
		ON CONFLICT (mac_address) DO UPDATE
		SET recharge_amount_bytes = EXCLUDED.recharge_amount_bytes,
		    recharge_period = EXCLUDED.recharge_period,
		    plafond_bytes = EXCLUDED.plafond_bytes,
		    next_recharge_at = EXCLUDED.next_recharge_at,
		    configured = true,
		    updated_at = CURRENT_TIMESTAMP
	`, mac, req.RechargeAmountBytes, req.RechargePeriod, req.PlafondBytes, nextRechargeAt)
	return err
}

func PolicyMatches(credit Account, policy Policy) bool {
	return optional.EqualInt64(credit.RechargeAmountBytes, policy.RechargeAmountBytes) &&
		optional.EqualString(credit.RechargePeriod, policy.RechargePeriod) &&
		optional.EqualInt64(credit.PlafondBytes, policy.PlafondBytes)
}

// ApplyPolicy grava so as 3 colunas de politica vindas do perfil
// (nunca configured, balance_bytes ou blocked_by_credit) - usada
// exclusivamente por credit.SyncFromProfile, so quando o perfil
// vinculado e do tipo credito (ver ali).
func ApplyPolicy(db *sql.DB, mac string, policy Policy) (Account, error) {
	existingPeriod, _, err := getDeviceCreditPeriod(db, mac)
	if err != nil {
		return Account{}, err
	}
	existingNext, err := getDeviceNextRechargeAt(db, mac)
	if err != nil {
		return Account{}, err
	}
	nextRechargeAt := computeNextRechargeAt(existingPeriod, existingNext, policy.RechargePeriod)

	var credit Account
	err = db.QueryRow(`
		UPDATE hotspot_device_credit
		SET recharge_amount_bytes = $2, recharge_period = $3, plafond_bytes = $4,
		    next_recharge_at = $5, updated_at = CURRENT_TIMESTAMP
		WHERE mac_address = $1
		RETURNING mac_address, enabled, balance_bytes, recharge_amount_bytes, recharge_period,
		          plafond_bytes, next_recharge_at, blocked_by_credit, configured
	`, mac, policy.RechargeAmountBytes, policy.RechargePeriod, policy.PlafondBytes, nextRechargeAt).Scan(
		&credit.MACAddress, &credit.Enabled, &credit.BalanceBytes, &credit.RechargeAmountBytes,
		&credit.RechargePeriod, &credit.PlafondBytes, &credit.NextRechargeAt, &credit.BlockedByCredit, &credit.Configured)
	return credit, err
}

package credit

import (
	"context"
	"database/sql"

	"bindnet/backend/internal/hotspot/credit/ledger"
	"bindnet/backend/internal/hotspot/store/limitstore"
	"bindnet/backend/internal/hotspot/store/profilestore"
	"bindnet/backend/internal/workerapi"
)

// SyncFromProfile mantem a politica de credito
// (rechargeAmount/rechargePeriod/plafond) do dispositivo em dia com o
// perfil vinculado - so age quando Configured=false (o dispositivo
// nunca teve config manual de credito nem resgatou um voucher, ver
// vouchers/routes.go). Nunca mexe em balance_bytes fora da regra de
// "so reseta o relogio de recarga se o periodo mudou"
// (computeNextRechargeAt, credit/recharge.go).
//
// Quem decide se o credito esta "ativo" de fato e sempre o limitstore.LimitType
// EFETIVO do dispositivo (profilestore.EffectiveDeviceLimits - perfil, ou o proprio
// override do dispositivo quando o perfil e "custom"), nunca um campo
// "enabled" gravado separadamente nem o limitstore.LimitType cru do perfil (um
// perfil "custom" cujo dispositivo escolheu "credit" tambem conta como
// credito ativo). A politica de recarga (rechargeAmount/period/plafond),
// porem, so vem do PERFIL quando e o proprio perfil (nao "custom") que
// da origem ao credito - um dispositivo com override "credit" sob um
// perfil "custom" configura sua propria politica via PATCH .../credit
// (credit/recharge.go), sem nada para herdar aqui.
func SyncFromProfile(ctx context.Context, db *sql.DB, worker *workerapi.Client, mac string) (ledger.Account, error) {
	credit, err := ledger.EnsureAccount(db, mac)
	if err != nil {
		return ledger.Account{}, err
	}
	if credit.Configured {
		return credit, nil
	}
	effective, err := profilestore.EffectiveDeviceLimits(db, mac)
	if err != nil {
		return ledger.Account{}, err
	}
	if effective.LimitType != limitstore.LimitTypeCredit {
		if credit.BlockedByCredit {
			if err := UnblockIfNeeded(ctx, db, worker, mac, &credit); err != nil {
				return ledger.Account{}, err
			}
		}
		return credit, nil
	}

	profileID, err := profilestore.DeviceProfileID(db, mac)
	if err != nil {
		return ledger.Account{}, err
	}
	profile, found, err := profilestore.GetProfile(db, profileID)
	if err != nil {
		return ledger.Account{}, err
	}
	if !found || profile.LimitType != limitstore.LimitTypeCredit {
		// credito efetivo veio do override "custom" do dispositivo, nao
		// do perfil - nao ha politica de perfil pra sincronizar aqui.
		return credit, nil
	}

	policy := ledger.Policy{
		RechargeAmountBytes: profile.CreditRechargeAmountBytes,
		RechargePeriod:      profile.CreditRechargePeriod,
		PlafondBytes:        profile.CreditPlafondBytes,
	}
	if ledger.PolicyMatches(credit, policy) {
		return credit, nil
	}
	return ledger.ApplyPolicy(db, mac, policy)
}

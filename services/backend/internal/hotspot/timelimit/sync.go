package timelimit

import (
	"context"
	"database/sql"

	"bindnet/backend/internal/hotspot/store/limitstore"
	"bindnet/backend/internal/hotspot/store/profilestore"
	"bindnet/backend/internal/hotspot/timelimit/budget"
	"bindnet/backend/internal/workerapi"
)

// SyncFromProfile mantem a politica de tempo do device em dia
// com o perfil vinculado - so age quando Configured=false (o device
// nunca configurou tempo manualmente). Espelha credit.SyncFromProfile.
// A politica so vem do perfil quando o proprio perfil e do tipo time
// (um device com override "time" sob um perfil "custom" configura a sua
// via PATCH .../time, sem nada para herdar aqui).
func SyncFromProfile(ctx context.Context, db *sql.DB, worker *workerapi.Client, mac string) (budget.Account, error) {
	t, err := budget.EnsureAccount(db, mac)
	if err != nil {
		return budget.Account{}, err
	}
	if t.Configured {
		return t, nil
	}
	effective, err := profilestore.EffectiveDeviceLimits(db, mac)
	if err != nil {
		return budget.Account{}, err
	}
	if effective.LimitType != limitstore.LimitTypeTime {
		if t.BlockedByTime {
			if err := unblockTimeIfNeeded(ctx, db, worker, mac, &t); err != nil {
				return budget.Account{}, err
			}
		}
		return t, nil
	}

	profileID, err := profilestore.DeviceProfileID(db, mac)
	if err != nil {
		return budget.Account{}, err
	}
	profile, found, err := profilestore.GetProfile(db, profileID)
	if err != nil {
		return budget.Account{}, err
	}
	if !found || profile.LimitType != limitstore.LimitTypeTime {
		return t, nil
	}
	policy := budget.PolicyFromProfile(profile)
	if budget.PolicyMatches(t, policy) {
		return t, nil
	}
	return budget.ApplyPolicy(db, mac, policy)
}

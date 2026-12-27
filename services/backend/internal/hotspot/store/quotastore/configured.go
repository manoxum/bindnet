package quotastore

import (
	"bindnet/backend/internal/hotspot/store/limitstore"
)

const (
	quotaPeriodDaily   = "daily"
	quotaPeriodWeekly  = "weekly"
	quotaPeriodMonthly = "monthly"
)

func IsValidQuotaPeriodType(t string) bool {
	switch t {
	case quotaPeriodDaily, quotaPeriodWeekly, quotaPeriodMonthly:
		return true
	default:
		return false
	}
}

// ConfiguredQuotaPeriods devolve os pares (tipo, teto) dos periodos que
// o admin efetivamente configurou em limits (ignora os que ficaram
// nil) - usada tanto por quota.ReconcileDevice quanto por
// quota.ListPeriods, pra nunca duas listas saírem dessincronizadas
// de quais periodos "contam".
func ConfiguredQuotaPeriods(limits limitstore.Limits) []struct {
	Type  string
	Quota *int64
	Unit  limitstore.RateUnit
} {
	all := []struct {
		Type  string
		Quota *int64
		Unit  limitstore.RateUnit
	}{
		{quotaPeriodDaily, limits.DailyQuotaBytes, limits.DailyQuotaUnit},
		{quotaPeriodWeekly, limits.WeeklyQuotaBytes, limits.WeeklyQuotaUnit},
		{quotaPeriodMonthly, limits.MonthlyQuotaBytes, limits.MonthlyQuotaUnit},
	}
	configured := make([]struct {
		Type  string
		Quota *int64
		Unit  limitstore.RateUnit
	}, 0, len(all))
	for _, p := range all {
		if p.Quota != nil {
			configured = append(configured, p)
		}
	}
	return configured
}

// quota.ReconcileDevice e o analogo de credit.ReconcileDevice para os ate
// 3 periodos de cota configurados: reseta cada periodo expirado,
// incrementa com o trafego deste ciclo, e bloqueia ao vivo (mesma
// infra do bloqueio por credito - enforcement.ApplyTrafficBlock +
// enforcement.ApplyCaptiveRedirect) assim que QUALQUER periodo configurado
// estoura. So chamada quando limits.limitstore.LimitType == limitstore.LimitTypeQuota (ver
// reconcile/loop.go).

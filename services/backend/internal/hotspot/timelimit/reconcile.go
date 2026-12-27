package timelimit

import (
	"context"
	"database/sql"
	"time"

	"bindnet/backend/internal/hotspot/enforcement"
	"bindnet/backend/internal/hotspot/store/limitstore"
	"bindnet/backend/internal/hotspot/timelimit/budget"
	"bindnet/backend/internal/workerapi"
)

// ReconcileDevice aplica a limitacao por tempo, chamado do ciclo de
// amostragem quando o limitstore.LimitType efetivo e "time" (irmao de
// credit.ReconcileDevice/quota.ReconcileDevice). Como so roda para
// clientes AO VIVO, no modo budget estar aqui ja significa "associado" -
// debita o tempo decorrido (decisao do plano: conta enquanto associado,
// mesmo ocioso). Bloqueia ao esgotar/vencer e DESBLOQUEIA sozinho quando
// o saldo volta (recarga) ou o deadline e estendido.
func ReconcileDevice(ctx context.Context, db *sql.DB, worker *workerapi.Client, mac, ip string) error {
	t, err := SyncFromProfile(ctx, db, worker, mac)
	if err != nil {
		return err
	}
	if t.Mode == limitstore.TimeModeDeadline {
		expired := t.DeadlineAt != nil && !time.Now().Before(*t.DeadlineAt)
		return setDeviceTimeBlock(ctx, db, worker, mac, ip, &t, expired)
	}
	return reconcileTimeBudget(ctx, db, worker, mac, ip, t)
}

func reconcileTimeBudget(ctx context.Context, db *sql.DB, worker *workerapi.Client, mac, ip string, t budget.Account) error {
	if t.BlockedByTime {
		// Mantem o marco de cobranca fresco enquanto bloqueado para nao
		// debitar o intervalo parado ao reabrir; se o saldo voltou
		// (recarga), desbloqueia.
		if err := budget.TouchCharged(db, mac); err != nil {
			return err
		}
		return setDeviceTimeBlock(ctx, db, worker, mac, ip, &t, t.BalanceSeconds <= 0)
	}
	// Bootstrap: um device novo (last_charged_at nulo) com recarga
	// periodica recebe o saldo do primeiro periodo AGORA, antes da
	// decisao de bloqueio - senao ficaria bloqueado ate a recarga
	// automatica do ciclo de 15s (janela de "1h/dia comeca bloqueado").
	// computeNextTimeRechargeAt ja ancora next_recharge_at em agora, entao
	// budget.AdvanceRecharge concede na hora. So no primeiro tick:
	// budget.Debit grava last_charged_at, entao este ramo nao repete.
	if t.BalanceSeconds <= 0 && t.RechargePeriod != nil && t.LastChargedAt == nil {
		if err := budget.AdvanceRecharge(db, mac); err != nil {
			return err
		}
		refreshed, err := budget.EnsureAccount(db, mac)
		if err != nil {
			return err
		}
		t = refreshed
	}
	newBalance, err := budget.Debit(db, mac)
	if err != nil {
		return err
	}
	if newBalance <= 0 {
		return setDeviceTimeBlock(ctx, db, worker, mac, ip, &t, true)
	}
	return nil
}

// setDeviceTimeBlock leva o device ao estado de bloqueio desejado,
// aplicando/removendo o traffic block + portal cativo ao vivo. Quando ja
// esta no estado certo e bloqueado, reforca ao vivo (idempotente - cobre
// regra perdida num restart do hotspot); quando ja esta desbloqueado,
// nao faz chamada nenhuma.
func setDeviceTimeBlock(ctx context.Context, db *sql.DB, worker *workerapi.Client, mac, ip string, t *budget.Account, blocked bool) error {
	if blocked == t.BlockedByTime {
		if blocked {
			enforcement.ApplyTrafficBlock(ctx, db, worker, mac, ip, true)
			enforcement.ApplyCaptiveRedirect(ctx, db, worker, mac, true)
		}
		return nil
	}
	if err := budget.SetBlockedFlag(db, mac, blocked); err != nil {
		return err
	}
	t.BlockedByTime = blocked
	enforcement.ApplyTrafficBlock(ctx, db, worker, mac, ip, blocked)
	enforcement.ApplyCaptiveRedirect(ctx, db, worker, mac, blocked)
	return nil
}

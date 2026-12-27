package credit

import (
	"context"
	"database/sql"

	"bindnet/backend/internal/hotspot/credit/ledger"
	"bindnet/backend/internal/hotspot/enforcement"
	"bindnet/backend/internal/hotspot/store/credittrace"
	"bindnet/backend/internal/hotspot/store/limitstore"
	"bindnet/backend/internal/workerapi"
)

// ReconcileDevice desconta o trafego deste ciclo do saldo de
// credito (so quando o limitstore.LimitType efetivo do dispositivo e "credit") e
// bloqueia ao vivo assim que o saldo zera - desbloquear e
// responsabilidade exclusiva de uma recarga (manual ou automatica) ou
// de uma troca de tipo (ver SyncFromProfile), nunca deste
// loop. Enquanto o dispositivo continuar bloqueado por credito, reforca
// o bloqueio a cada ciclo (auto-cura): o hotspot flusha o chain
// BINDNET-HOTSPOT a cada start/apply, o que apagaria as regras DROP
// junto - reenviar aqui, mesmo idioma ja usado por shaping.EnsureDevice.
// O trace bruto no Mongo (creditTrace) e gravado pra TODO dispositivo,
// tipo credito ou nao - e o que alimenta o detalhe de consumo de uma
// sessao (GET .../sessions/{id}/consumption, ver sessions/routes.go);
// fora do tipo credito so o trace acontece, o saldo nunca e debitado
// (nao ha "conta" pra descontar).
func ReconcileDevice(ctx context.Context, db *sql.DB, worker *workerapi.Client, creditTrace *credittrace.Client, mac, ip string, effectiveType limitstore.LimitType, totalBytes int64) error {
	credit, err := SyncFromProfile(ctx, db, worker, mac)
	if err != nil {
		return err
	}
	if effectiveType != limitstore.LimitTypeCredit {
		if totalBytes == 0 {
			return nil
		}
		return creditTrace.RecordDebit(ctx, mac, -totalBytes, credit.BalanceBytes)
	}
	if credit.BlockedByCredit {
		enforcement.ApplyTrafficBlock(ctx, db, worker, mac, ip, true)
		enforcement.ApplyCaptiveRedirect(ctx, db, worker, mac, true)
	}
	if totalBytes == 0 {
		return nil
	}
	newBalance, err := ledger.Debit(ctx, db, creditTrace, mac, totalBytes)
	if err != nil {
		return err
	}
	if newBalance <= 0 && !credit.BlockedByCredit {
		if err := ledger.Block(db, mac); err != nil {
			return err
		}
		enforcement.ApplyTrafficBlock(ctx, db, worker, mac, ip, true)
		enforcement.ApplyCaptiveRedirect(ctx, db, worker, mac, true)
	}
	return nil
}

package quota

import (
	"context"
	"database/sql"
	"log"

	"bindnet/backend/internal/hotspot/connected"
	"bindnet/backend/internal/hotspot/enforcement"
	"bindnet/backend/internal/hotspot/store/limitstore"
	"bindnet/backend/internal/hotspot/store/profilestore"
	"bindnet/backend/internal/hotspot/store/quotastore"
	"bindnet/backend/internal/hotspot/store/settings"
	"bindnet/backend/internal/workerapi"
)

func ReconcileDevice(ctx context.Context, db *sql.DB, worker *workerapi.Client, mac, ip string, limits limitstore.Limits, deltaDown, deltaUp int64) error {
	anyExceeded := false
	for _, p := range quotastore.ConfiguredQuotaPeriods(limits) {
		if _, err := quotastore.EnsureDeviceQuotaPeriodRow(db, mac, p.Type); err != nil {
			return err
		}
		if err := quotastore.ResetDeviceQuotaPeriodIfExpired(db, mac, p.Type); err != nil {
			return err
		}
		usage, err := quotastore.IncrementDeviceQuotaPeriod(db, mac, p.Type, deltaDown, deltaUp)
		if err != nil {
			return err
		}
		exceeded := quotastore.DeviceQuotaPeriodExceeded(p.Quota, usage)
		if exceeded != usage.Blocked {
			if err := quotastore.SetDeviceQuotaPeriodBlocked(db, mac, p.Type, exceeded); err != nil {
				return err
			}
		}
		anyExceeded = anyExceeded || exceeded
	}
	enforcement.ApplyTrafficBlock(ctx, db, worker, mac, ip, anyExceeded)
	enforcement.ApplyCaptiveRedirect(ctx, db, worker, mac, anyExceeded)
	return nil
}

// ClearStaleBlock desfaz um bloqueio por cota deixado de um
// limitstore.LimitType anterior - chamada quando o dispositivo nao e (mais) do
// tipo "quota" (trocou pra credito/ilimitado), mesmo espirito do
// desbloqueio em credit.SyncFromProfile para credito. No-op se
// nenhum periodo estiver marcado como bloqueado.
func ClearStaleBlock(ctx context.Context, db *sql.DB, worker *workerapi.Client, mac, ip string) error {
	rows, err := db.Query(`SELECT period_type FROM hotspot_device_quota_periods WHERE mac_address = $1 AND blocked = true`, mac)
	if err != nil {
		return err
	}
	var stale []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			rows.Close()
			return err
		}
		stale = append(stale, t)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if len(stale) == 0 {
		return nil
	}
	for _, t := range stale {
		if err := quotastore.SetDeviceQuotaPeriodBlocked(db, mac, t, false); err != nil {
			return err
		}
	}
	enforcement.ApplyTrafficBlock(ctx, db, worker, mac, ip, false)
	enforcement.ApplyCaptiveRedirect(ctx, db, worker, mac, false)
	return nil
}

// applyDeviceQuotaLive reavalia e reaplica ao vivo o bloqueio por cota
// de um dispositivo (mesmo espirito de shaping.ApplyDeviceLive) - usada
// depois do reset manual de um periodo, ja que so zerar aquele periodo
// nao deve desbloquear o MAC sozinho se outro periodo configurado
// ainda estiver estourado. Deltas 0 - so reavalia o estado atual, nao
// soma trafego novo. So age se o dispositivo estiver conectado agora e
// for do tipo cota (senao nao ha nada pra reaplicar; o proximo ciclo de
// reconciliacao cobre).
func applyDeviceQuotaLive(ctx context.Context, db *sql.DB, worker *workerapi.Client, mac string) {
	iface, err := settings.WifiInterface(ctx, db)
	if err != nil {
		log.Printf("[backend] reset de cota do dispositivo %s persistido, mas nao foi possivel ler WIFI_INTERFACE: %v", mac, err)
		return
	}
	ip, found := connected.IPOf(ctx, worker, iface, mac)
	if !found {
		return
	}
	limits, err := profilestore.EffectiveDeviceLimits(db, mac)
	if err != nil {
		log.Printf("[backend] reset de cota do dispositivo %s persistido, mas falha ao reler limites: %v", mac, err)
		return
	}
	if limits.LimitType != limitstore.LimitTypeQuota {
		return
	}
	if err := ReconcileDevice(ctx, db, worker, mac, ip, limits, 0, 0); err != nil {
		log.Printf("[backend] reset de cota do dispositivo %s persistido, mas aplicacao ao vivo falhou: %v", mac, err)
	}
}

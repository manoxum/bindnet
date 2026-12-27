// Package usage acumula e expoe o consumo diario por dispositivo.
package usage

import (
	"context"
	"database/sql"
	"log"
	"sync"
	"time"
)

// Daily acumula em memoria os deltas de trafego da amostragem de 1s
// e grava-os por minuto em hotspot_device_daily_usage - gravar no banco a
// cada segundo por dispositivo seria caro sem ganho nenhum para um
// historico diario.
var Daily = &dailyUsageAccumulator{pending: map[string]*usageDelta{}}

type usageDelta struct {
	download int64
	upload   int64
}

type dailyUsageAccumulator struct {
	mu      sync.Mutex
	pending map[string]*usageDelta
}

func (a *dailyUsageAccumulator) Add(mac string, download, upload int64) {
	if download <= 0 && upload <= 0 {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	delta := a.pending[mac]
	if delta == nil {
		delta = &usageDelta{}
		a.pending[mac] = delta
	}
	delta.download += max(download, 0)
	delta.upload += max(upload, 0)
}

func (a *dailyUsageAccumulator) drain() map[string]*usageDelta {
	a.mu.Lock()
	defer a.mu.Unlock()
	drained := a.pending
	a.pending = map[string]*usageDelta{}
	return drained
}

// StartFlushLoop grava o acumulado a cada intervalo. O dia e o
// do fuso de operacao (time.Local, ver settings.ApplyTimezone).
func StartFlushLoop(ctx context.Context, db *sql.DB, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := flushDailyUsage(ctx, db, Daily.drain(), time.Now()); err != nil {
				log.Printf("[backend] gravacao do consumo diario falhou: %v", err)
			}
		}
	}
}

func flushDailyUsage(ctx context.Context, db *sql.DB, deltas map[string]*usageDelta, now time.Time) error {
	day := now.Format("2006-01-02")
	macs := make([]string, 0, len(deltas))
	for mac, delta := range deltas {
		macs = append(macs, mac)
		if _, err := db.ExecContext(ctx, `
			INSERT INTO hotspot_device_daily_usage (mac, day, download_bytes, upload_bytes)
			VALUES ($1, $2::date, $3, $4)
			ON CONFLICT (mac, day) DO UPDATE SET
				download_bytes = hotspot_device_daily_usage.download_bytes + EXCLUDED.download_bytes,
				upload_bytes = hotspot_device_daily_usage.upload_bytes + EXCLUDED.upload_bytes`,
			mac, day, delta.download, delta.upload); err != nil {
			return err
		}
	}
	alertDailyUsage(ctx, db, day, macs)
	return nil
}

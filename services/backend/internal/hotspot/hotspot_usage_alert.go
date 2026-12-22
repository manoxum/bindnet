package hotspot

import (
	"context"
	"database/sql"
	"fmt"
	"sync"

	"bindnet/backend/internal/notify"
)

// usageAlerted lembra quem ja foi avisado hoje (chave dia|mac), para o
// alerta de consumo diario sair uma vez por dispositivo por dia.
var usageAlerted = struct {
	sync.Mutex
	keys map[string]bool
}{keys: map[string]bool{}}

// alertDailyUsage avisa quando um dos MACs acabados de gravar passou o
// limite diario configurado nas notificacoes.
func alertDailyUsage(ctx context.Context, db *sql.DB, day string, macs []string) {
	cfg, err := notify.Load(ctx, db)
	if err != nil || cfg.AlertDailyUsageMB <= 0 || len(macs) == 0 {
		return
	}
	limit := int64(cfg.AlertDailyUsageMB) * 1024 * 1024
	for _, mac := range macs {
		key := day + "|" + mac
		usageAlerted.Lock()
		done := usageAlerted.keys[key]
		usageAlerted.Unlock()
		if done {
			continue
		}
		var total int64
		var name string
		err := db.QueryRowContext(ctx, `
			SELECT u.download_bytes + u.upload_bytes,
				coalesce(nullif(i.alias, ''), nullif(i.device_name, ''), nullif(i.vendor, ''), u.mac)
			FROM hotspot_device_daily_usage u LEFT JOIN hotspot_device_info i ON i.mac_address = u.mac
			WHERE u.mac = $1 AND u.day = $2::date`, mac, day).Scan(&total, &name)
		if err != nil || total < limit {
			continue
		}
		usageAlerted.Lock()
		usageAlerted.keys[key] = true
		usageAlerted.Unlock()
		notify.Send(ctx, db, "📊 Consumo alto: "+name,
			fmt.Sprintf("%s já usou %.1f MB hoje (limite de alerta: %d MB).", mac, float64(total)/1024/1024, cfg.AlertDailyUsageMB))
	}
}

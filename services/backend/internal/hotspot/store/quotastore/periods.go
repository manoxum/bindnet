// Package quotastore guarda os periodos de cota por dispositivo.
package quotastore

import (
	"database/sql"
	"time"
)

// DeviceQuotaPeriod e o acumulado do periodo corrente de UM dos
// 3 tetos possiveis (diario/semanal/mensal) de UM dispositivo - so
// existe linha para o periodo que o admin efetivamente configurou (ver
// EnsureDeviceQuotaPeriodRow), nunca as 3 de uma vez se so 1 ou 2
// estiverem em uso. "Blocked" e bloqueio rigido (nunca throttle) - ver
// quota.ReconcileDevice.
type DeviceQuotaPeriod struct {
	MACAddress    string
	PeriodType    string
	DownloadBytes int64
	UploadBytes   int64
	PeriodStart   time.Time
	PeriodEnd     time.Time
	Blocked       bool
}

func EnsureDeviceQuotaPeriodRow(db *sql.DB, mac, periodType string) (DeviceQuotaPeriod, error) {
	var p DeviceQuotaPeriod
	err := db.QueryRow(`
		INSERT INTO hotspot_device_quota_periods (mac_address, period_type)
		VALUES ($1, $2)
		ON CONFLICT (mac_address, period_type) DO UPDATE SET mac_address = EXCLUDED.mac_address
		RETURNING mac_address, period_type, download_bytes, upload_bytes, period_start, period_end, blocked
	`, mac, periodType).Scan(&p.MACAddress, &p.PeriodType, &p.DownloadBytes, &p.UploadBytes,
		&p.PeriodStart, &p.PeriodEnd, &p.Blocked)
	return p, err
}

// ResetDeviceQuotaPeriodIfExpired e o equivalente por periodo de
// resetGlobalPeriodIfExpired (store/trafficstore/usage.go) - reusa o mesmo
// periodInterval (whitelist fixa "daily"/"weekly"/"monthly").
func ResetDeviceQuotaPeriodIfExpired(db *sql.DB, mac, periodType string) error {
	_, err := db.Exec(`
		UPDATE hotspot_device_quota_periods
		SET download_bytes = 0, upload_bytes = 0, blocked = false,
		    period_start = CURRENT_TIMESTAMP,
		    period_end = CURRENT_TIMESTAMP + interval '`+periodInterval(periodType)+`'
		WHERE mac_address = $1 AND period_type = $2 AND period_end <= CURRENT_TIMESTAMP
	`, mac, periodType)
	return err
}

// ResetDeviceQuotaPeriodNow e a acao manual do botao "Resetar" (ver
// requisito de reset por periodo) - zera o acumulado e reinicia a
// janela a partir de agora, mesmo que o periodo atual ainda nao tenha
// expirado. Nao desbloqueia sozinho o dispositivo (outro periodo
// configurado pode continuar estourado) - quem decide isso e
// quota.ReconcileDevice no proximo ciclo/aplicacao ao vivo.
func ResetDeviceQuotaPeriodNow(db *sql.DB, mac, periodType string) error {
	_, err := db.Exec(`
		UPDATE hotspot_device_quota_periods
		SET download_bytes = 0, upload_bytes = 0, blocked = false,
		    period_start = CURRENT_TIMESTAMP,
		    period_end = CURRENT_TIMESTAMP + interval '`+periodInterval(periodType)+`',
		    updated_at = CURRENT_TIMESTAMP
		WHERE mac_address = $1 AND period_type = $2
	`, mac, periodType)
	return err
}

func IncrementDeviceQuotaPeriod(db *sql.DB, mac, periodType string, deltaDown, deltaUp int64) (DeviceQuotaPeriod, error) {
	var p DeviceQuotaPeriod
	err := db.QueryRow(`
		UPDATE hotspot_device_quota_periods
		SET download_bytes = download_bytes + $3, upload_bytes = upload_bytes + $4, updated_at = CURRENT_TIMESTAMP
		WHERE mac_address = $1 AND period_type = $2
		RETURNING mac_address, period_type, download_bytes, upload_bytes, period_start, period_end, blocked
	`, mac, periodType, deltaDown, deltaUp).Scan(&p.MACAddress, &p.PeriodType, &p.DownloadBytes, &p.UploadBytes,
		&p.PeriodStart, &p.PeriodEnd, &p.Blocked)
	return p, err
}

func SetDeviceQuotaPeriodBlocked(db *sql.DB, mac, periodType string, blocked bool) error {
	_, err := db.Exec(`
		UPDATE hotspot_device_quota_periods SET blocked = $3, updated_at = CURRENT_TIMESTAMP
		WHERE mac_address = $1 AND period_type = $2
	`, mac, periodType, blocked)
	return err
}

func DeviceQuotaPeriodExceeded(quotaBytes *int64, usage DeviceQuotaPeriod) bool {
	if quotaBytes == nil {
		return false
	}
	return usage.DownloadBytes+usage.UploadBytes >= *quotaBytes
}

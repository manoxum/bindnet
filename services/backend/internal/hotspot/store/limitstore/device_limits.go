package limitstore

import (
	"database/sql"
)

func GetDeviceLimits(db *sql.DB, mac string) (Limits, bool, error) {
	var limits Limits
	err := db.QueryRow(`
		SELECT download_rate_value, download_rate_unit, upload_rate_value, upload_rate_unit,
		       limit_type, daily_quota_bytes, daily_quota_unit, weekly_quota_bytes, weekly_quota_unit,
		       monthly_quota_bytes, monthly_quota_unit
		FROM hotspot_device_limits WHERE mac_address = $1
	`, mac).Scan(&limits.DownloadRateValue, &limits.DownloadRateUnit, &limits.UploadRateValue, &limits.UploadRateUnit,
		&limits.LimitType, &limits.DailyQuotaBytes, &limits.DailyQuotaUnit, &limits.WeeklyQuotaBytes, &limits.WeeklyQuotaUnit,
		&limits.MonthlyQuotaBytes, &limits.MonthlyQuotaUnit)
	if err == sql.ErrNoRows {
		return Limits{}, false, nil
	}
	if err != nil {
		return Limits{}, false, err
	}
	return NormalizeDeviceLimitUnits(limits), true, nil
}

func UpsertDeviceLimits(db *sql.DB, mac string, limits Limits) error {
	limits = NormalizeDeviceLimitUnits(limits)
	_, err := db.Exec(`
		INSERT INTO hotspot_device_limits (mac_address, download_rate_value, download_rate_unit, upload_rate_value, upload_rate_unit,
		                                    limit_type, daily_quota_bytes, daily_quota_unit, weekly_quota_bytes, weekly_quota_unit,
		                                    monthly_quota_bytes, monthly_quota_unit, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, CURRENT_TIMESTAMP)
		ON CONFLICT (mac_address) DO UPDATE
		SET download_rate_value = EXCLUDED.download_rate_value,
		    download_rate_unit = EXCLUDED.download_rate_unit,
		    upload_rate_value = EXCLUDED.upload_rate_value,
		    upload_rate_unit = EXCLUDED.upload_rate_unit,
		    limit_type = EXCLUDED.limit_type,
		    daily_quota_bytes = EXCLUDED.daily_quota_bytes,
		    daily_quota_unit = EXCLUDED.daily_quota_unit,
		    weekly_quota_bytes = EXCLUDED.weekly_quota_bytes,
		    weekly_quota_unit = EXCLUDED.weekly_quota_unit,
		    monthly_quota_bytes = EXCLUDED.monthly_quota_bytes,
		    monthly_quota_unit = EXCLUDED.monthly_quota_unit,
		    updated_at = CURRENT_TIMESTAMP
	`, mac, limits.DownloadRateValue, limits.DownloadRateUnit, limits.UploadRateValue, limits.UploadRateUnit,
		limits.LimitType, limits.DailyQuotaBytes, limits.DailyQuotaUnit, limits.WeeklyQuotaBytes, limits.WeeklyQuotaUnit,
		limits.MonthlyQuotaBytes, limits.MonthlyQuotaUnit)
	return err
}

// setDeviceLimitType troca so o limit_type de um dispositivo (cria o
// override se nao existir, preserva taxa/cota ja configuradas se
// existir) - usado pelo resgate de voucher (vouchers/routes.go) para
// ativar o modo credito automaticamente: e a unica acao de auto-servico
// do usuario final, sem acesso ao painel para trocar o tipo manualmente
// pela aba de limites.
func setDeviceLimitType(db *sql.DB, mac string, t LimitType) error {
	_, err := db.Exec(`
		INSERT INTO hotspot_device_limits (mac_address, limit_type)
		VALUES ($1, $2)
		ON CONFLICT (mac_address) DO UPDATE SET limit_type = EXCLUDED.limit_type, updated_at = CURRENT_TIMESTAMP
	`, mac, t)
	return err
}

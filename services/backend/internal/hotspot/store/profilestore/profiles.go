package profilestore

import (
	"database/sql"

	"bindnet/backend/internal/hotspot/store/limitstore"
)

const profileColumns = `
	id, name, is_default,
	download_rate_value, download_rate_unit, upload_rate_value, upload_rate_unit,
	limit_type, daily_quota_bytes, daily_quota_unit, weekly_quota_bytes, weekly_quota_unit,
	monthly_quota_bytes, monthly_quota_unit,
	credit_recharge_amount_bytes, credit_recharge_period, credit_plafond_bytes,
	time_mode, time_recharge_seconds, time_recharge_period, time_plafond_seconds, time_deadline_at,
	allow_internal_communication
`

func scanProfile(row interface{ Scan(...any) error }) (Profile, error) {
	var p Profile
	err := row.Scan(&p.ID, &p.Name, &p.IsDefault,
		&p.DownloadRateValue, &p.DownloadRateUnit, &p.UploadRateValue, &p.UploadRateUnit,
		&p.LimitType, &p.DailyQuotaBytes, &p.DailyQuotaUnit, &p.WeeklyQuotaBytes, &p.WeeklyQuotaUnit,
		&p.MonthlyQuotaBytes, &p.MonthlyQuotaUnit,
		&p.CreditRechargeAmountBytes, &p.CreditRechargePeriod, &p.CreditPlafondBytes,
		&p.TimeMode, &p.TimeRechargeSeconds, &p.TimeRechargePeriod, &p.TimePlafondSeconds, &p.TimeDeadlineAt,
		&p.AllowInternalCommunication)
	if err != nil {
		return Profile{}, err
	}
	p.Limits = limitstore.NormalizeDeviceLimitUnits(p.Limits)
	return p, nil
}

func ListProfiles(db *sql.DB) ([]Profile, error) {
	rows, err := db.Query(`SELECT ` + profileColumns + ` FROM hotspot_profiles ORDER BY is_default DESC, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	profiles := []Profile{}
	for rows.Next() {
		profile, err := scanProfile(rows)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, profile)
	}
	return profiles, rows.Err()
}

func GetProfile(db *sql.DB, id string) (Profile, bool, error) {
	profile, err := scanProfile(db.QueryRow(`SELECT `+profileColumns+` FROM hotspot_profiles WHERE id = $1`, id))
	if err == sql.ErrNoRows {
		return Profile{}, false, nil
	}
	if err != nil {
		return Profile{}, false, err
	}
	return profile, true, nil
}

func GetProfileLimits(db *sql.DB, id string) (limitstore.Limits, bool, error) {
	var limits limitstore.Limits
	err := db.QueryRow(`
		SELECT download_rate_value, download_rate_unit, upload_rate_value, upload_rate_unit,
		       limit_type, daily_quota_bytes, daily_quota_unit, weekly_quota_bytes, weekly_quota_unit,
		       monthly_quota_bytes, monthly_quota_unit
		FROM hotspot_profiles WHERE id = $1
	`, id).Scan(&limits.DownloadRateValue, &limits.DownloadRateUnit, &limits.UploadRateValue, &limits.UploadRateUnit,
		&limits.LimitType, &limits.DailyQuotaBytes, &limits.DailyQuotaUnit, &limits.WeeklyQuotaBytes, &limits.WeeklyQuotaUnit,
		&limits.MonthlyQuotaBytes, &limits.MonthlyQuotaUnit)
	if err == sql.ErrNoRows {
		return limitstore.Limits{}, false, nil
	}
	if err != nil {
		return limitstore.Limits{}, false, err
	}
	return limitstore.NormalizeDeviceLimitUnits(limits), true, nil
}

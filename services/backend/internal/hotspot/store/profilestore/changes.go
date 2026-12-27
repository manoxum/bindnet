package profilestore

import (
	"database/sql"
	"errors"

	"bindnet/backend/internal/hotspot/store/commstore"
	"bindnet/backend/internal/hotspot/store/limitstore"
	"bindnet/backend/internal/hotspot/store/pgerr"
)

// ErrNameTaken e devolvido por InsertProfile/UpdateProfile
// quando o nome ja esta em uso por outro perfil (violacao da constraint
// UNIQUE em hotspot_profiles.name) - o handler HTTP traduz isso pra 409.
var ErrNameTaken = errors.New("ja existe um perfil com esse nome")

// ErrIsDefault e devolvido por DeleteProfile quando o
// alvo e o perfil "Padrao" semeado pela migration - protegido a nivel
// de app (nao ha CHECK no banco que impeca deletar a linha is_default,
// so o indice unico que garante no maximo um is_default=true).
var ErrIsDefault = errors.New("o perfil padrao nao pode ser removido")

func InsertProfile(db *sql.DB, req ProfileRequest) (Profile, error) {
	req.Limits = limitstore.NormalizeDeviceLimitUnits(req.Limits)
	profile, err := scanProfile(db.QueryRow(`
		INSERT INTO hotspot_profiles (
			name, download_rate_value, download_rate_unit, upload_rate_value, upload_rate_unit,
			limit_type, daily_quota_bytes, daily_quota_unit, weekly_quota_bytes, weekly_quota_unit,
			monthly_quota_bytes, monthly_quota_unit,
			credit_recharge_amount_bytes, credit_recharge_period, credit_plafond_bytes,
			time_mode, time_recharge_seconds, time_recharge_period, time_plafond_seconds, time_deadline_at,
			allow_internal_communication
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21)
		RETURNING `+profileColumns,
		req.Name, req.DownloadRateValue, req.DownloadRateUnit, req.UploadRateValue, req.UploadRateUnit,
		req.LimitType, req.DailyQuotaBytes, req.DailyQuotaUnit, req.WeeklyQuotaBytes, req.WeeklyQuotaUnit,
		req.MonthlyQuotaBytes, req.MonthlyQuotaUnit,
		req.CreditRechargeAmountBytes, req.CreditRechargePeriod, req.CreditPlafondBytes,
		req.TimeMode, req.TimeRechargeSeconds, req.TimeRechargePeriod, req.TimePlafondSeconds, req.TimeDeadlineAt,
		req.AllowInternalCommunication,
	))
	if pgerr.IsUniqueViolation(err) {
		return Profile{}, ErrNameTaken
	}
	return profile, err
}

func UpdateProfile(db *sql.DB, id string, req ProfileRequest) (Profile, bool, error) {
	req.Limits = limitstore.NormalizeDeviceLimitUnits(req.Limits)
	profile, err := scanProfile(db.QueryRow(`
		UPDATE hotspot_profiles
		SET name = $2, download_rate_value = $3, download_rate_unit = $4, upload_rate_value = $5, upload_rate_unit = $6,
		    limit_type = $7, daily_quota_bytes = $8, daily_quota_unit = $9, weekly_quota_bytes = $10, weekly_quota_unit = $11,
		    monthly_quota_bytes = $12, monthly_quota_unit = $13,
		    credit_recharge_amount_bytes = $14, credit_recharge_period = $15, credit_plafond_bytes = $16,
		    time_mode = $17, time_recharge_seconds = $18, time_recharge_period = $19, time_plafond_seconds = $20, time_deadline_at = $21,
		    allow_internal_communication = $22,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
		RETURNING `+profileColumns,
		id, req.Name, req.DownloadRateValue, req.DownloadRateUnit, req.UploadRateValue, req.UploadRateUnit,
		req.LimitType, req.DailyQuotaBytes, req.DailyQuotaUnit, req.WeeklyQuotaBytes, req.WeeklyQuotaUnit,
		req.MonthlyQuotaBytes, req.MonthlyQuotaUnit,
		req.CreditRechargeAmountBytes, req.CreditRechargePeriod, req.CreditPlafondBytes,
		req.TimeMode, req.TimeRechargeSeconds, req.TimeRechargePeriod, req.TimePlafondSeconds, req.TimeDeadlineAt,
		req.AllowInternalCommunication,
	))
	if pgerr.IsUniqueViolation(err) {
		return Profile{}, false, ErrNameTaken
	}
	if err == sql.ErrNoRows {
		return Profile{}, false, nil
	}
	if err != nil {
		return Profile{}, false, err
	}
	return profile, true, nil
}

// DeleteProfile reatribui todo dispositivo vinculado ao perfil Padrao
// antes de apagar - nunca deixa hotspot_device_info.profile_id
// apontando para um perfil que nao existe mais.
func DeleteProfile(db *sql.DB, id string) error {
	var isDefault bool
	if err := db.QueryRow(`SELECT is_default FROM hotspot_profiles WHERE id = $1`, id).Scan(&isDefault); err == sql.ErrNoRows {
		return nil
	} else if err != nil {
		return err
	}
	if isDefault {
		return ErrIsDefault
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`UPDATE hotspot_device_info SET profile_id = $1 WHERE profile_id = $2`, DefaultProfileID, id); err != nil {
		return err
	}
	// Regras de comunicacao que referenciam o perfil sao removidas na
	// mesma transacao (refs polimorficas, sem FK no banco - ver
	// store/commstore/rules.go): regra orfa apontando pra perfil apagado
	// nunca deve sobrar avaliavel no motor de isolamento.
	if err := commstore.DeleteCommRulesForProfileTx(tx, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM hotspot_profiles WHERE id = $1`, id); err != nil {
		return err
	}
	return tx.Commit()
}

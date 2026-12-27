package profilestore

import (
	"database/sql"

	"bindnet/backend/internal/hotspot/store/limitstore"
)

// DeviceProfileID devolve o perfil vinculado ao MAC, ou o Padrao se o
// dispositivo nunca foi visto (sem linha em hotspot_device_info) ou a
// coluna profile_id estiver nula.
func DeviceProfileID(db *sql.DB, mac string) (string, error) {
	var profileID sql.NullString
	err := db.QueryRow(`SELECT profile_id FROM hotspot_device_info WHERE mac_address = $1`, mac).Scan(&profileID)
	if err == sql.ErrNoRows {
		return DefaultProfileID, nil
	}
	if err != nil {
		return "", err
	}
	if !profileID.Valid {
		return DefaultProfileID, nil
	}
	return profileID.String, nil
}

// EffectiveDeviceLimits resolve os limites que devem valer agora para
// um MAC: o perfil vinculado decide o limite inteiro, A MENOS que o
// perfil seja do tipo "custom" - nesse caso (e so nesse caso) o
// override proprio do dispositivo (hotspot_device_limits) e quem
// decide, com "unlimited" como padrao enquanto o dispositivo ainda nao
// tiver configurado nada. Um override deixado de uma configuracao
// antiga fica dormente/ignorado se o perfil vinculado deixar de ser
// "custom".
func EffectiveDeviceLimits(db *sql.DB, mac string) (limitstore.Limits, error) {
	profileID, err := DeviceProfileID(db, mac)
	if err != nil {
		return limitstore.Limits{}, err
	}
	profileLimits, found, err := GetProfileLimits(db, profileID)
	if err != nil {
		return limitstore.Limits{}, err
	}
	if !found || profileLimits.LimitType != limitstore.LimitTypeCustom {
		return profileLimits, nil
	}
	deviceLimits, found, err := limitstore.GetDeviceLimits(db, mac)
	if err != nil {
		return limitstore.Limits{}, err
	}
	if !found {
		return limitstore.NormalizeDeviceLimitUnits(limitstore.Limits{LimitType: limitstore.LimitTypeUnlimited}), nil
	}
	return deviceLimits, nil
}

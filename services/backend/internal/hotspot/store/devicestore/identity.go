package devicestore

import (
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// ErrAliasTaken e devolvido por UpdateDeviceIdentity
// quando o alias ja esta em uso por outro dispositivo (violacao da
// constraint UNIQUE em hotspot_device_info.alias) - o handler HTTP
// traduz isso pra 409 Conflict.
var ErrAliasTaken = errors.New("alias ja esta em uso por outro dispositivo")

// IdentityEdit e um patch parcial dos campos editaveis a mao
// pelo admin (modal "Identificar" no frontend) - ponteiro nil = campo
// omitido no corpo do PATCH, mantem o valor atual; ponteiro apontando
// para "" = limpa o campo explicitamente. Ver UpdateDeviceIdentity.
type IdentityEdit struct {
	Alias      *string
	Vendor     *string
	DeviceName *string
	OSName     *string
}

func mergeNullableString(current sql.NullString, override *string) sql.NullString {
	if override == nil {
		return current
	}
	return sql.NullString{String: *override, Valid: *override != ""}
}

// UpdateDeviceIdentity grava edicoes manuais de alias/vendor/
// deviceName/osName - so mexe nos campos presentes em edit (os demais
// preservam o valor atual, lido primeiro do banco), ao contrario de
// UpsertDeviceInfo (fluxo automatico de "Buscar
// automaticamente", que sempre substitui os 3 campos + confidence
// juntos). Edicao manual marca confidence=100 quando vendor/deviceName/
// osName ficam preenchidos (sinaliza "definido a mao", nao heuristica).
func UpdateDeviceIdentity(db *sql.DB, mac string, edit IdentityEdit) error {
	current, _, err := DeviceInfoByMAC(db, mac)
	if err != nil {
		return err
	}

	alias := mergeNullableString(current.Alias, edit.Alias)
	vendor := mergeNullableString(current.Vendor, edit.Vendor)
	deviceName := mergeNullableString(current.DeviceName, edit.DeviceName)
	osName := mergeNullableString(current.OSName, edit.OSName)

	confidence := current.Confidence
	if edit.Vendor != nil || edit.DeviceName != nil || edit.OSName != nil {
		confidence = sql.NullInt64{}
		if vendor.Valid || deviceName.Valid || osName.Valid {
			confidence = sql.NullInt64{Int64: 100, Valid: true}
		}
	}

	_, err = db.Exec(`
		INSERT INTO hotspot_device_info (mac_address, alias, vendor, device_name, os_name, confidence, fetched_at)
		VALUES ($1, $2, $3, $4, $5, $6, CURRENT_TIMESTAMP)
		ON CONFLICT (mac_address) DO UPDATE
		SET alias = EXCLUDED.alias,
		    vendor = EXCLUDED.vendor,
		    device_name = EXCLUDED.device_name,
		    os_name = EXCLUDED.os_name,
		    confidence = EXCLUDED.confidence,
		    fetched_at = EXCLUDED.fetched_at
	`, mac, nullableString(alias), nullableString(vendor), nullableString(deviceName), nullableString(osName), nullableInt(confidence))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrAliasTaken
		}
		return err
	}
	return nil
}

package devicestore

import (
	"database/sql"
)

func DeviceInfoMap(db *sql.DB) (map[string]DeviceInfo, error) {
	rows, err := db.Query(`
		SELECT mac_address, vendor, device_name, os_name, confidence, alias
		FROM hotspot_device_info
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	infos := map[string]DeviceInfo{}
	for rows.Next() {
		var info DeviceInfo
		if err := rows.Scan(&info.MACAddress, &info.Vendor, &info.DeviceName, &info.OSName, &info.Confidence, &info.Alias); err != nil {
			return nil, err
		}
		infos[info.MACAddress] = info
	}
	return infos, rows.Err()
}

func DeviceInfoByMAC(db *sql.DB, mac string) (DeviceInfo, bool, error) {
	var info DeviceInfo
	err := db.QueryRow(`
		SELECT mac_address, vendor, device_name, os_name, confidence, alias
		FROM hotspot_device_info
		WHERE mac_address = $1
	`, mac).Scan(&info.MACAddress, &info.Vendor, &info.DeviceName, &info.OSName, &info.Confidence, &info.Alias)
	if err == nil {
		return info, DeviceInfoHasData(info), nil
	}
	if err == sql.ErrNoRows {
		return DeviceInfo{}, false, nil
	}
	return DeviceInfo{}, false, err
}

func DeviceInfoHasData(info DeviceInfo) bool {
	return (info.Vendor.Valid && info.Vendor.String != "") ||
		(info.DeviceName.Valid && info.DeviceName.String != "") ||
		(info.OSName.Valid && info.OSName.String != "") ||
		info.Confidence.Valid
}

func UpsertDeviceInfo(db *sql.DB, info DeviceInfo) error {
	_, err := db.Exec(`
		INSERT INTO hotspot_device_info (mac_address, vendor, device_name, os_name, confidence, fetched_at)
		VALUES ($1, $2, $3, $4, $5, CURRENT_TIMESTAMP)
		ON CONFLICT (mac_address) DO UPDATE
		SET vendor = EXCLUDED.vendor,
		    device_name = EXCLUDED.device_name,
		    os_name = EXCLUDED.os_name,
		    confidence = EXCLUDED.confidence,
		    fetched_at = CURRENT_TIMESTAMP
	`, info.MACAddress, nullableString(info.Vendor), nullableString(info.DeviceName), nullableString(info.OSName), nullableInt(info.Confidence))
	return err
}

func nullableString(value sql.NullString) any {
	if !value.Valid {
		return nil
	}
	return value.String
}

func nullableInt(value sql.NullInt64) any {
	if !value.Valid {
		return nil
	}
	return value.Int64
}

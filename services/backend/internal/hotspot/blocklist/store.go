package blocklist

import (
	"database/sql"
	"time"
)

type hotspotBlockedDevice struct {
	MACAddress string    `json:"macAddress"`
	Note       string    `json:"note,omitempty"`
	Mode       string    `json:"mode"`
	BlockedAt  time.Time `json:"blockedAt"`
}

// BlockedSet devolve o conjunto de MACs bloqueados manualmente
// pelo admin, mapeado para o "mode" do bloqueio ("deauth" ou
// "traffic") - usado por devicestore.DeviceBlockReason para distinguir bloqueio
// completo (desconectado do Wi-Fi) de corte so de trafego (dispositivo
// continua associado).
func BlockedSet(db *sql.DB) (map[string]string, error) {
	rows, err := db.Query(`SELECT mac_address, mode FROM hotspot_blocked_devices`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	blocked := map[string]string{}
	for rows.Next() {
		var mac, mode string
		if err := rows.Scan(&mac, &mode); err != nil {
			return nil, err
		}
		blocked[mac] = mode
	}
	return blocked, rows.Err()
}

func listHotspotBlockedDevices(db *sql.DB) ([]hotspotBlockedDevice, error) {
	rows, err := db.Query(`
		SELECT mac_address, COALESCE(note, ''), mode, blocked_at
		FROM hotspot_blocked_devices
		ORDER BY blocked_at DESC, mac_address
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	devices := []hotspotBlockedDevice{}
	for rows.Next() {
		var device hotspotBlockedDevice
		if err := rows.Scan(&device.MACAddress, &device.Note, &device.Mode, &device.BlockedAt); err != nil {
			return nil, err
		}
		devices = append(devices, device)
	}
	return devices, rows.Err()
}

func upsertHotspotBlockedDevice(db *sql.DB, mac, note, mode string) (hotspotBlockedDevice, error) {
	var device hotspotBlockedDevice
	err := db.QueryRow(`
		INSERT INTO hotspot_blocked_devices (mac_address, note, mode, blocked_at)
		VALUES ($1, NULLIF($2, ''), $3, CURRENT_TIMESTAMP)
		ON CONFLICT (mac_address) DO UPDATE
		SET note = EXCLUDED.note,
		    mode = EXCLUDED.mode,
		    blocked_at = CURRENT_TIMESTAMP
		RETURNING mac_address, COALESCE(note, ''), mode, blocked_at
	`, mac, note, mode).Scan(&device.MACAddress, &device.Note, &device.Mode, &device.BlockedAt)
	return device, err
}

func BlockedMode(db *sql.DB, mac string) (mode string, found bool, err error) {
	err = db.QueryRow(`SELECT mode FROM hotspot_blocked_devices WHERE mac_address = $1`, mac).Scan(&mode)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return mode, true, nil
}

func deleteHotspotBlockedDevice(db *sql.DB, mac string) error {
	_, err := db.Exec(`DELETE FROM hotspot_blocked_devices WHERE mac_address = $1`, mac)
	return err
}

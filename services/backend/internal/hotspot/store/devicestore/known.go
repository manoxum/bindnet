package devicestore

import (
	"database/sql"
)

// RecordDeviceSeen marca que o MAC apareceu na lista de clientes ao
// vivo agora - chamado a cada listagem de clientes
// (devices.ListEnriched). first_seen_at so e gravado na
// primeira vez (INSERT); conflitos so atualizam last_seen_at, nunca
// mexem em vendor/device_name/os_name/alias/confidence (campos
// exclusivos dos fluxos de identificacao/edicao manual).
func RecordDeviceSeen(db *sql.DB, mac string) error {
	_, err := db.Exec(`
		INSERT INTO hotspot_device_info (mac_address, first_seen_at, last_seen_at)
		VALUES ($1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (mac_address) DO UPDATE SET last_seen_at = CURRENT_TIMESTAMP
	`, mac)
	return err
}

// ListKnownDevices devolve todo dispositivo ja visto conectado
// alguma vez (first_seen_at nao nulo - exclui linhas criadas so por
// identificacao/alias manual num MAC que nunca chegou a conectar).
func ListKnownDevices(db *sql.DB) ([]KnownDevice, error) {
	rows, err := db.Query(`
		SELECT mac_address, vendor, device_name, os_name, alias, first_seen_at, last_seen_at
		FROM hotspot_device_info
		WHERE first_seen_at IS NOT NULL
		ORDER BY last_seen_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	devices := []KnownDevice{}
	for rows.Next() {
		var device KnownDevice
		if err := rows.Scan(&device.MACAddress, &device.Vendor, &device.DeviceName, &device.OSName,
			&device.Alias, &device.FirstSeenAt, &device.LastSeenAt); err != nil {
			return nil, err
		}
		devices = append(devices, device)
	}
	return devices, rows.Err()
}

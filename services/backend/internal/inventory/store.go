// Package inventory mantem o inventario de dispositivos da rede local:
// amostra periodicamente a tabela ARP do host (pelo worker), guarda cada
// MAC visto com fabricante (OUI local) e deixa o operador dar um nome e
// acordar o dispositivo por Wake-on-LAN.
package inventory

import (
	"context"
	"database/sql"
	"time"
)

// Device e uma linha do inventario, como a API devolve ao painel.
type Device struct {
	MAC           string    `json:"mac"`
	Name          string    `json:"name"`
	Vendor        string    `json:"vendor"`
	LastIP        string    `json:"lastIp"`
	LastInterface string    `json:"lastInterface"`
	FirstSeenAt   time.Time `json:"firstSeenAt"`
	LastSeenAt    time.Time `json:"lastSeenAt"`
	Online        bool      `json:"online"`
}

// onlineWindow: visto na ARP ha menos disto conta como ligado.
const onlineWindow = 3 * time.Minute

func listDevices(ctx context.Context, db *sql.DB) ([]Device, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT mac, name, vendor, last_ip, last_interface, first_seen_at, last_seen_at
		FROM lan_devices ORDER BY last_seen_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	devices := []Device{}
	now := time.Now()
	for rows.Next() {
		var d Device
		if err := rows.Scan(&d.MAC, &d.Name, &d.Vendor, &d.LastIP, &d.LastInterface, &d.FirstSeenAt, &d.LastSeenAt); err != nil {
			return nil, err
		}
		d.Online = now.Sub(d.LastSeenAt) < onlineWindow
		devices = append(devices, d)
	}
	return devices, rows.Err()
}

// upsertSeen grava o MAC visto agora e devolve se e a primeira vez
// (xmax = 0 so numa linha acabada de inserir).
func upsertSeen(ctx context.Context, db *sql.DB, mac, ip, iface, vendor string) (bool, error) {
	var inserted bool
	err := db.QueryRowContext(ctx, `
		INSERT INTO lan_devices (mac, vendor, last_ip, last_interface, first_seen_at, last_seen_at)
		VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT (mac) DO UPDATE SET
			last_ip = EXCLUDED.last_ip,
			last_interface = EXCLUDED.last_interface,
			vendor = CASE WHEN lan_devices.vendor = '' THEN EXCLUDED.vendor ELSE lan_devices.vendor END,
			last_seen_at = CURRENT_TIMESTAMP
		RETURNING (xmax = 0)`, mac, vendor, ip, iface).Scan(&inserted)
	return inserted, err
}

func rename(ctx context.Context, db *sql.DB, mac, name string) (bool, error) {
	result, err := db.ExecContext(ctx, `UPDATE lan_devices SET name = $2 WHERE mac = $1`, mac, name)
	if err != nil {
		return false, err
	}
	affected, _ := result.RowsAffected()
	return affected > 0, nil
}

func remove(ctx context.Context, db *sql.DB, mac string) error {
	_, err := db.ExecContext(ctx, `DELETE FROM lan_devices WHERE mac = $1`, mac)
	return err
}

// Package sessionstore guarda as sessoes de ligacao dos dispositivos.
package sessionstore

import (
	"database/sql"
	"time"
)

type DeviceSession struct {
	ID         int64
	MACAddress string
	StartedAt  time.Time
	EndedAt    sql.NullTime
	TotalBytes int64
}

// EnsureOpen abre uma sessao para o MAC se ele nao tiver
// nenhuma em aberto - upsert idempotente sobre o indice unico parcial
// hotspot_device_sessions_open_mac_idx, chamado a cada ciclo de
// reconciliacao para todo cliente ao vivo (ver reconcileDevice).
func EnsureOpen(db *sql.DB, mac string) error {
	_, err := db.Exec(`
		INSERT INTO hotspot_device_sessions (mac_address)
		VALUES ($1)
		ON CONFLICT (mac_address) WHERE ended_at IS NULL DO NOTHING
	`, mac)
	return err
}

// CloseStale fecha toda sessao em aberto cujo MAC nao esta
// mais entre os clientes ao vivo deste ciclo - liveMacs vazio (hotspot
// sem clientes, ou parado) fecha todas. Chamado uma vez por ciclo em
// reconcileHotspotOnce, nao por dispositivo.
func CloseStale(db *sql.DB, liveMacs []string) error {
	_, err := db.Exec(`
		UPDATE hotspot_device_sessions
		SET ended_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP
		WHERE ended_at IS NULL AND NOT (mac_address = ANY($1::text[]))
	`, liveMacs)
	return err
}

// IncrementConsumption soma o trafego deste ciclo (deltaDown+
// deltaUp, chamado de reconcileDevice pra todo dispositivo ao vivo,
// com ou sem credito) ao total da sessao em aberto do MAC - no-op se
// nao houver sessao aberta (nao deveria acontecer, ja que
// reconcileDevice sempre chama EnsureOpen antes).
func IncrementConsumption(db *sql.DB, mac string, amountBytes int64) error {
	_, err := db.Exec(`
		UPDATE hotspot_device_sessions
		SET total_bytes = total_bytes + $2, updated_at = CURRENT_TIMESTAMP
		WHERE mac_address = $1 AND ended_at IS NULL
	`, mac, amountBytes)
	return err
}

func GetDeviceSession(db *sql.DB, mac string, id int64) (DeviceSession, error) {
	var s DeviceSession
	err := db.QueryRow(`
		SELECT id, mac_address, started_at, ended_at, total_bytes
		FROM hotspot_device_sessions
		WHERE mac_address = $1 AND id = $2
	`, mac, id).Scan(&s.ID, &s.MACAddress, &s.StartedAt, &s.EndedAt, &s.TotalBytes)
	return s, err
}

package hotspot

import (
	"database/sql"
	"time"
)

// deviceImpairment e a simulacao de rede ma ativa de um dispositivo (netem
// no worker, ver shaping/impairment.go). Mesmo formato JSON do worker.
type deviceImpairment struct {
	DelayMs     int        `json:"delayMs"`
	JitterMs    int        `json:"jitterMs"`
	LossPercent float64    `json:"lossPercent"`
	RateKbit    int        `json:"rateKbit"`
	ExpiresAt   *time.Time `json:"expiresAt,omitempty"`
}

func (i deviceImpairment) valid() bool {
	return i.DelayMs >= 0 && i.DelayMs <= 5000 && i.JitterMs >= 0 && i.JitterMs <= i.DelayMs &&
		i.LossPercent >= 0 && i.LossPercent <= 100 && i.RateKbit >= 0 && i.RateKbit <= 1_000_000 &&
		(i.DelayMs > 0 || i.LossPercent > 0 || i.RateKbit > 0)
}

// activeDeviceImpairment devolve a simulacao ainda valida do MAC, ou nil.
// Uma linha expirada e ignorada (e apagada no proximo set/clear).
func activeDeviceImpairment(db *sql.DB, mac string) (*deviceImpairment, error) {
	var imp deviceImpairment
	var expires time.Time
	err := db.QueryRow(`
		SELECT delay_ms, jitter_ms, loss_percent, rate_kbit, expires_at
		FROM hotspot_device_impairments WHERE mac = $1 AND expires_at > CURRENT_TIMESTAMP`, mac).
		Scan(&imp.DelayMs, &imp.JitterMs, &imp.LossPercent, &imp.RateKbit, &expires)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	imp.ExpiresAt = &expires
	return &imp, nil
}

func saveDeviceImpairment(db *sql.DB, mac string, imp deviceImpairment, duration time.Duration) error {
	_, err := db.Exec(`
		INSERT INTO hotspot_device_impairments (mac, delay_ms, jitter_ms, loss_percent, rate_kbit, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (mac) DO UPDATE SET delay_ms = EXCLUDED.delay_ms, jitter_ms = EXCLUDED.jitter_ms,
			loss_percent = EXCLUDED.loss_percent, rate_kbit = EXCLUDED.rate_kbit,
			expires_at = EXCLUDED.expires_at, created_at = CURRENT_TIMESTAMP`,
		mac, imp.DelayMs, imp.JitterMs, imp.LossPercent, imp.RateKbit, time.Now().Add(duration))
	return err
}

func clearDeviceImpairment(db *sql.DB, mac string) error {
	_, err := db.Exec(`DELETE FROM hotspot_device_impairments WHERE mac = $1 OR expires_at < CURRENT_TIMESTAMP`, mac)
	return err
}

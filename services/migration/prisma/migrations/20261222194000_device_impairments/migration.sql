-- Simulacao de rede ma por dispositivo do hotspot (Rede local ->
-- Diagnostico, ver services/backend/internal/hotspot/hotspot_impairment*.go).
-- Sempre temporaria: expira em expires_at e o ciclo de reconciliacao tira a netem.
CREATE TABLE IF NOT EXISTS hotspot_device_impairments ();
ALTER TABLE hotspot_device_impairments ADD COLUMN IF NOT EXISTS mac TEXT PRIMARY KEY;
ALTER TABLE hotspot_device_impairments ADD COLUMN IF NOT EXISTS delay_ms INTEGER NOT NULL DEFAULT 0;
ALTER TABLE hotspot_device_impairments ADD COLUMN IF NOT EXISTS jitter_ms INTEGER NOT NULL DEFAULT 0;
ALTER TABLE hotspot_device_impairments ADD COLUMN IF NOT EXISTS loss_percent DOUBLE PRECISION NOT NULL DEFAULT 0;
ALTER TABLE hotspot_device_impairments ADD COLUMN IF NOT EXISTS rate_kbit INTEGER NOT NULL DEFAULT 0;
ALTER TABLE hotspot_device_impairments ADD COLUMN IF NOT EXISTS expires_at TIMESTAMPTZ NOT NULL;
ALTER TABLE hotspot_device_impairments ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;

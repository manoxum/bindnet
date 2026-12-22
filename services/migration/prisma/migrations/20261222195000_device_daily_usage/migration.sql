-- Consumo diario por dispositivo do hotspot (Rede local -> Estatisticas,
-- ver services/backend/internal/hotspot/hotspot_daily_usage*.go). Acumulado
-- em memoria a partir da amostragem de 1s e gravado a cada minuto.
CREATE TABLE IF NOT EXISTS hotspot_device_daily_usage ();
ALTER TABLE hotspot_device_daily_usage ADD COLUMN IF NOT EXISTS id BIGSERIAL PRIMARY KEY;
ALTER TABLE hotspot_device_daily_usage ADD COLUMN IF NOT EXISTS mac TEXT NOT NULL DEFAULT '';
-- Dia no fuso de operacao do painel.
ALTER TABLE hotspot_device_daily_usage ADD COLUMN IF NOT EXISTS day DATE NOT NULL DEFAULT CURRENT_DATE;
ALTER TABLE hotspot_device_daily_usage ADD COLUMN IF NOT EXISTS download_bytes BIGINT NOT NULL DEFAULT 0;
ALTER TABLE hotspot_device_daily_usage ADD COLUMN IF NOT EXISTS upload_bytes BIGINT NOT NULL DEFAULT 0;
CREATE UNIQUE INDEX IF NOT EXISTS hotspot_device_daily_usage_mac_day_idx ON hotspot_device_daily_usage (mac, day);
CREATE INDEX IF NOT EXISTS hotspot_device_daily_usage_day_idx ON hotspot_device_daily_usage (day);

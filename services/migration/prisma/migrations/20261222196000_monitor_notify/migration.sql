-- Notificacoes (ntfy/Telegram) e monitor de disponibilidade (Servicos ->
-- Monitor, ver services/backend/internal/notify e internal/monitor).

-- Canais e alertas (linha unica). O token do Telegram nunca volta ao browser.
CREATE TABLE IF NOT EXISTS notify_config ();
ALTER TABLE notify_config ADD COLUMN IF NOT EXISTS id INTEGER PRIMARY KEY DEFAULT 1 CHECK (id = 1);
ALTER TABLE notify_config ADD COLUMN IF NOT EXISTS ntfy_url TEXT NOT NULL DEFAULT '';
ALTER TABLE notify_config ADD COLUMN IF NOT EXISTS telegram_token TEXT NOT NULL DEFAULT '';
ALTER TABLE notify_config ADD COLUMN IF NOT EXISTS telegram_chat_id TEXT NOT NULL DEFAULT '';
ALTER TABLE notify_config ADD COLUMN IF NOT EXISTS alert_new_device BOOLEAN NOT NULL DEFAULT false;
-- Alerta quando um dispositivo do hotspot passa este consumo num dia (0 = desligado).
ALTER TABLE notify_config ADD COLUMN IF NOT EXISTS alert_daily_usage_mb INTEGER NOT NULL DEFAULT 0;
ALTER TABLE notify_config ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;
INSERT INTO notify_config (id) VALUES (1) ON CONFLICT (id) DO NOTHING;

-- Alvos do monitor de disponibilidade.
CREATE TABLE IF NOT EXISTS monitor_targets ();
ALTER TABLE monitor_targets ADD COLUMN IF NOT EXISTS id UUID PRIMARY KEY DEFAULT gen_random_uuid();
ALTER TABLE monitor_targets ADD COLUMN IF NOT EXISTS name TEXT NOT NULL DEFAULT '';
-- 'http' (target = URL) ou 'tcp' (target = host:porta).
ALTER TABLE monitor_targets ADD COLUMN IF NOT EXISTS kind TEXT NOT NULL DEFAULT 'http' CHECK (kind IN ('http','tcp'));
ALTER TABLE monitor_targets ADD COLUMN IF NOT EXISTS target TEXT NOT NULL DEFAULT '';
ALTER TABLE monitor_targets ADD COLUMN IF NOT EXISTS interval_seconds INTEGER NOT NULL DEFAULT 60 CHECK (interval_seconds BETWEEN 30 AND 3600);
ALTER TABLE monitor_targets ADD COLUMN IF NOT EXISTS enabled BOOLEAN NOT NULL DEFAULT true;
ALTER TABLE monitor_targets ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'unknown';
ALTER TABLE monitor_targets ADD COLUMN IF NOT EXISTS last_error TEXT NOT NULL DEFAULT '';
ALTER TABLE monitor_targets ADD COLUMN IF NOT EXISTS latency_ms INTEGER NOT NULL DEFAULT 0;
ALTER TABLE monitor_targets ADD COLUMN IF NOT EXISTS checked_at TIMESTAMPTZ;
ALTER TABLE monitor_targets ADD COLUMN IF NOT EXISTS changed_at TIMESTAMPTZ;
ALTER TABLE monitor_targets ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;

-- Historico de mudancas de estado (so as viragens up/down).
CREATE TABLE IF NOT EXISTS monitor_events ();
ALTER TABLE monitor_events ADD COLUMN IF NOT EXISTS id BIGSERIAL PRIMARY KEY;
ALTER TABLE monitor_events ADD COLUMN IF NOT EXISTS target_id UUID NOT NULL;
ALTER TABLE monitor_events ADD COLUMN IF NOT EXISTS at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;
ALTER TABLE monitor_events ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT '';
ALTER TABLE monitor_events ADD COLUMN IF NOT EXISTS error TEXT NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS monitor_events_target_at_idx ON monitor_events (target_id, at DESC);

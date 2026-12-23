-- Centro de notificacoes do painel (sino): eventos da malha, emparelhamento,
-- ficheiros, monitor e sistema. Retencao curta (ver backend/internal/notify/feed.go).
CREATE TABLE IF NOT EXISTS panel_notifications ();
ALTER TABLE panel_notifications ADD COLUMN IF NOT EXISTS id BIGSERIAL PRIMARY KEY;
-- mesh | pairing | files | monitor | hotspot | backup | system
ALTER TABLE panel_notifications ADD COLUMN IF NOT EXISTS kind TEXT NOT NULL DEFAULT 'system';
ALTER TABLE panel_notifications ADD COLUMN IF NOT EXISTS title TEXT NOT NULL DEFAULT '';
ALTER TABLE panel_notifications ADD COLUMN IF NOT EXISTS message TEXT NOT NULL DEFAULT '';
-- Rota do painel a abrir ao clicar (ex.: /bindnets, /files#receive).
ALTER TABLE panel_notifications ADD COLUMN IF NOT EXISTS link TEXT NOT NULL DEFAULT '';
ALTER TABLE panel_notifications ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;
ALTER TABLE panel_notifications ADD COLUMN IF NOT EXISTS read_at TIMESTAMPTZ;
CREATE INDEX IF NOT EXISTS panel_notifications_created_idx ON panel_notifications (created_at DESC);

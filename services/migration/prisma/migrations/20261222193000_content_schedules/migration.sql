-- Controlo parental por horario (DNS e conteudo -> Filtros, ver
-- services/backend/internal/hotspot/hotspot_content_schedule*.go): durante a
-- janela, o perfil/dispositivo alvo passa a usar o plano de conteudo
-- indicado (ex.: um plano "sem internet", politica padrao block).
CREATE TABLE IF NOT EXISTS hotspot_content_schedules ();
ALTER TABLE hotspot_content_schedules ADD COLUMN IF NOT EXISTS id UUID PRIMARY KEY DEFAULT gen_random_uuid();
ALTER TABLE hotspot_content_schedules ADD COLUMN IF NOT EXISTS name TEXT NOT NULL DEFAULT '';
-- 'profile' (target_id = hotspot_profiles.id) ou 'device' (target_id = MAC).
ALTER TABLE hotspot_content_schedules ADD COLUMN IF NOT EXISTS target_type TEXT NOT NULL DEFAULT 'profile' CHECK (target_type IN ('profile','device'));
ALTER TABLE hotspot_content_schedules ADD COLUMN IF NOT EXISTS target_id TEXT NOT NULL DEFAULT '';
ALTER TABLE hotspot_content_schedules ADD COLUMN IF NOT EXISTS plan_id UUID NOT NULL;
-- Dias ISO separados por virgula (1 = segunda ... 7 = domingo).
ALTER TABLE hotspot_content_schedules ADD COLUMN IF NOT EXISTS days TEXT NOT NULL DEFAULT '1,2,3,4,5,6,7';
-- Minutos desde a meia-noite (fuso de operacao). end <= start atravessa a meia-noite.
ALTER TABLE hotspot_content_schedules ADD COLUMN IF NOT EXISTS start_minute INTEGER NOT NULL DEFAULT 1320 CHECK (start_minute BETWEEN 0 AND 1439);
ALTER TABLE hotspot_content_schedules ADD COLUMN IF NOT EXISTS end_minute INTEGER NOT NULL DEFAULT 420 CHECK (end_minute BETWEEN 0 AND 1439);
ALTER TABLE hotspot_content_schedules ADD COLUMN IF NOT EXISTS enabled BOOLEAN NOT NULL DEFAULT true;
ALTER TABLE hotspot_content_schedules ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;
CREATE INDEX IF NOT EXISTS hotspot_content_schedules_target_idx ON hotspot_content_schedules (target_type, target_id);

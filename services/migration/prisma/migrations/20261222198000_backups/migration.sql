-- Copias de seguranca da configuracao (Sistema -> Copias de seguranca, ver
-- services/backend/internal/backup). Segredos (frase-passe, senha WebDAV,
-- tokens do Google) ficam so aqui e nunca voltam ao browser.
CREATE TABLE IF NOT EXISTS backup_config ();
ALTER TABLE backup_config ADD COLUMN IF NOT EXISTS id INTEGER PRIMARY KEY DEFAULT 1 CHECK (id = 1);
ALTER TABLE backup_config ADD COLUMN IF NOT EXISTS schedule_enabled BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE backup_config ADD COLUMN IF NOT EXISTS interval_hours INTEGER NOT NULL DEFAULT 24 CHECK (interval_hours BETWEEN 1 AND 720);
ALTER TABLE backup_config ADD COLUMN IF NOT EXISTS keep_count INTEGER NOT NULL DEFAULT 7 CHECK (keep_count BETWEEN 1 AND 100);
ALTER TABLE backup_config ADD COLUMN IF NOT EXISTS passphrase TEXT NOT NULL DEFAULT '';
ALTER TABLE backup_config ADD COLUMN IF NOT EXISTS local_enabled BOOLEAN NOT NULL DEFAULT true;
ALTER TABLE backup_config ADD COLUMN IF NOT EXISTS webdav_url TEXT NOT NULL DEFAULT '';
ALTER TABLE backup_config ADD COLUMN IF NOT EXISTS webdav_user TEXT NOT NULL DEFAULT '';
ALTER TABLE backup_config ADD COLUMN IF NOT EXISTS webdav_password TEXT NOT NULL DEFAULT '';
ALTER TABLE backup_config ADD COLUMN IF NOT EXISTS gdrive_client_id TEXT NOT NULL DEFAULT '';
ALTER TABLE backup_config ADD COLUMN IF NOT EXISTS gdrive_client_secret TEXT NOT NULL DEFAULT '';
ALTER TABLE backup_config ADD COLUMN IF NOT EXISTS gdrive_refresh_token TEXT NOT NULL DEFAULT '';
ALTER TABLE backup_config ADD COLUMN IF NOT EXISTS gdrive_account TEXT NOT NULL DEFAULT '';
ALTER TABLE backup_config ADD COLUMN IF NOT EXISTS last_run_at TIMESTAMPTZ;
ALTER TABLE backup_config ADD COLUMN IF NOT EXISTS last_error TEXT NOT NULL DEFAULT '';
INSERT INTO backup_config (id) VALUES (1) ON CONFLICT (id) DO NOTHING;

-- Cada copia enviada a um destino (para a retencao saber o que apagar).
CREATE TABLE IF NOT EXISTS backup_runs ();
ALTER TABLE backup_runs ADD COLUMN IF NOT EXISTS id BIGSERIAL PRIMARY KEY;
ALTER TABLE backup_runs ADD COLUMN IF NOT EXISTS destination TEXT NOT NULL DEFAULT '';
ALTER TABLE backup_runs ADD COLUMN IF NOT EXISTS name TEXT NOT NULL DEFAULT '';
-- Chave no MinIO, URL no WebDAV ou id do ficheiro no Google Drive.
ALTER TABLE backup_runs ADD COLUMN IF NOT EXISTS ref TEXT NOT NULL DEFAULT '';
ALTER TABLE backup_runs ADD COLUMN IF NOT EXISTS size_bytes BIGINT NOT NULL DEFAULT 0;
ALTER TABLE backup_runs ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;
CREATE INDEX IF NOT EXISTS backup_runs_destination_idx ON backup_runs (destination, created_at DESC);

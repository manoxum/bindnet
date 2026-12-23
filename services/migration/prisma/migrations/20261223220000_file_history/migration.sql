-- Historico de ficheiros enviados (partilhas e descargas feitas pelo relay do
-- browser) e recebidos (caixas de rececao). Registo permanente: apagar um
-- ficheiro recebido nao apaga a sua entrada aqui.
CREATE TABLE IF NOT EXISTS file_history ();
ALTER TABLE file_history ADD COLUMN IF NOT EXISTS id UUID PRIMARY KEY DEFAULT gen_random_uuid();
-- 'sent' | 'received'
ALTER TABLE file_history ADD COLUMN IF NOT EXISTS direction TEXT NOT NULL DEFAULT 'sent';
-- 'file' | 'folder'
ALTER TABLE file_history ADD COLUMN IF NOT EXISTS kind TEXT NOT NULL DEFAULT 'file';
ALTER TABLE file_history ADD COLUMN IF NOT EXISTS name TEXT NOT NULL DEFAULT '';
ALTER TABLE file_history ADD COLUMN IF NOT EXISTS size_bytes BIGINT NOT NULL DEFAULT 0;
ALTER TABLE file_history ADD COLUMN IF NOT EXISTS items INTEGER NOT NULL DEFAULT 1;
-- IP de quem descarregou (sent) ou de quem enviou (received).
ALTER TABLE file_history ADD COLUMN IF NOT EXISTS remote TEXT NOT NULL DEFAULT '';
ALTER TABLE file_history ADD COLUMN IF NOT EXISTS bytes BIGINT NOT NULL DEFAULT 0;
-- 'shared' | 'completed' | 'failed'
ALTER TABLE file_history ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'completed';
-- Nome da caixa de rececao (received).
ALTER TABLE file_history ADD COLUMN IF NOT EXISTS origin TEXT NOT NULL DEFAULT '';
ALTER TABLE file_history ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;
CREATE INDEX IF NOT EXISTS file_history_direction_idx ON file_history (direction, created_at DESC);

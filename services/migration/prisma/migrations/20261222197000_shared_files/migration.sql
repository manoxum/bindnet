-- Partilha de ficheiros local (Servicos -> Ficheiros, ver
-- services/backend/internal/files). Conteudo no MinIO (bucket bindnet-files);
-- aqui so os metadados, o link publico (token) e as caixas de rececao.
CREATE TABLE IF NOT EXISTS file_drop_boxes ();
-- O id e o proprio token secreto do link de envio.
ALTER TABLE file_drop_boxes ADD COLUMN IF NOT EXISTS id TEXT PRIMARY KEY;
ALTER TABLE file_drop_boxes ADD COLUMN IF NOT EXISTS name TEXT NOT NULL DEFAULT '';
ALTER TABLE file_drop_boxes ADD COLUMN IF NOT EXISTS expires_at TIMESTAMPTZ NOT NULL;
ALTER TABLE file_drop_boxes ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;

CREATE TABLE IF NOT EXISTS shared_files ();
ALTER TABLE shared_files ADD COLUMN IF NOT EXISTS id UUID PRIMARY KEY DEFAULT gen_random_uuid();
ALTER TABLE shared_files ADD COLUMN IF NOT EXISTS name TEXT NOT NULL DEFAULT '';
ALTER TABLE shared_files ADD COLUMN IF NOT EXISTS size_bytes BIGINT NOT NULL DEFAULT 0;
ALTER TABLE shared_files ADD COLUMN IF NOT EXISTS content_type TEXT NOT NULL DEFAULT 'application/octet-stream';
ALTER TABLE shared_files ADD COLUMN IF NOT EXISTS object_key TEXT NOT NULL DEFAULT '';
-- Token do link publico de download (rodar o token revoga o link antigo).
ALTER TABLE shared_files ADD COLUMN IF NOT EXISTS share_token TEXT UNIQUE;
-- Caixa de rececao por onde chegou ('' = enviado pelo painel).
ALTER TABLE shared_files ADD COLUMN IF NOT EXISTS box_id TEXT NOT NULL DEFAULT '';
ALTER TABLE shared_files ADD COLUMN IF NOT EXISTS downloads INTEGER NOT NULL DEFAULT 0;
ALTER TABLE shared_files ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;
CREATE INDEX IF NOT EXISTS shared_files_box_idx ON shared_files (box_id);

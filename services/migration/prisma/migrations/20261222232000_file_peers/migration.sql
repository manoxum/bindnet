-- Ficheiros na malha (Servicos -> Ficheiros, ver services/backend/internal/files):
-- ficheiros recebidos de Bindnets emparelhados (pendentes ate o operador aceitar),
-- ficheiros visiveis para os pares e disponibilizacao pelo link do gateway
-- (Pangolin) da malha, por ficheiro e por caixa de rececao.
ALTER TABLE shared_files ADD COLUMN IF NOT EXISTS peer_visible BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE shared_files ADD COLUMN IF NOT EXISTS public_link BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE file_drop_boxes ADD COLUMN IF NOT EXISTS public_link BOOLEAN NOT NULL DEFAULT FALSE;

CREATE TABLE IF NOT EXISTS peer_files_in ();
ALTER TABLE peer_files_in ADD COLUMN IF NOT EXISTS id UUID PRIMARY KEY DEFAULT gen_random_uuid();
ALTER TABLE peer_files_in ADD COLUMN IF NOT EXISTS pairing_id TEXT NOT NULL DEFAULT '';
ALTER TABLE peer_files_in ADD COLUMN IF NOT EXISTS peer_name TEXT NOT NULL DEFAULT '';
ALTER TABLE peer_files_in ADD COLUMN IF NOT EXISTS name TEXT NOT NULL DEFAULT '';
ALTER TABLE peer_files_in ADD COLUMN IF NOT EXISTS size_bytes BIGINT NOT NULL DEFAULT 0;
ALTER TABLE peer_files_in ADD COLUMN IF NOT EXISTS content_type TEXT NOT NULL DEFAULT 'application/octet-stream';
ALTER TABLE peer_files_in ADD COLUMN IF NOT EXISTS object_key TEXT NOT NULL DEFAULT '';
-- pending (a espera de aceitacao) | accepted (ja passou para shared_files)
ALTER TABLE peer_files_in ADD COLUMN IF NOT EXISTS state TEXT NOT NULL DEFAULT 'pending';
ALTER TABLE peer_files_in ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;
CREATE INDEX IF NOT EXISTS peer_files_in_pairing_idx ON peer_files_in (pairing_id, state);

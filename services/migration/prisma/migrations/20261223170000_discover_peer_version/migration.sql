-- Versao anunciada pelo Bindnet encontrado na busca (vazia nas versoes antigas).
ALTER TABLE discover_peers ADD COLUMN IF NOT EXISTS version TEXT NOT NULL DEFAULT '';

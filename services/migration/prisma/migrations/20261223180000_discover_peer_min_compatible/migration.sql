-- Versao mais antiga com que o Bindnet encontrado interopera (vazia nas antigas).
ALTER TABLE discover_peers ADD COLUMN IF NOT EXISTS min_compatible TEXT NOT NULL DEFAULT '';
